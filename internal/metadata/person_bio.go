package metadata

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/Silo-Server/silo-server/internal/catalog"
	"github.com/Silo-Server/silo-server/internal/models"
)

const (
	// personBioWait is how long a person page waits for a biography that is
	// being localized. Clients read a complete person once, so a page that
	// answered at once would show the English text until it is opened again.
	personBioWait = 3 * time.Second
	// personBioTimeout bounds one localization. The claim outlives it, so a
	// second node never starts while the first is still working.
	personBioTimeout = 2 * time.Minute
	personBioLease   = 5 * time.Minute
	// personBioSlots is how many biographies one node localizes at a time.
	// A view that finds no slot answers in English and the next view asks.
	personBioSlots = 4

	// How soon a biography that could not be localized is looked up again:
	// after a provider or AI failure, and when nobody has one.
	personBioFailureRetry = 15 * time.Minute
	personBioMissingRetry = 24 * time.Hour
)

// PersonBioStore keeps localized biographies; see catalog.PersonRepository.
type PersonBioStore interface {
	LocalizedBio(ctx context.Context, id int64, language, baseBio string) (string, error)
	ClaimBioLocalization(ctx context.Context, id int64, language, baseBio string, lease time.Duration) (bool, error)
	FinishBioLocalization(ctx context.Context, id int64, language, baseBio, bio, source string, retryAfter time.Duration) error
}

// PersonBioProvider finds a biography a metadata provider has in a language,
// or empty.
type PersonBioProvider interface {
	ProviderBio(ctx context.Context, person models.Person, language string) (string, error)
}

// PersonBioTranslator translates a biography, or answers empty while AI
// translation is off.
type PersonBioTranslator interface {
	TranslateBio(ctx context.Context, name, bio, language string) (string, error)
}

// PersonBioService serves biographies in the viewer's language. It looks one
// up when a viewer opens the person, never for a whole cast.
type PersonBioService struct {
	appCtx     context.Context //nolint:containedctx // localizations outlive the request that started them
	store      PersonBioStore
	provider   PersonBioProvider
	translator PersonBioTranslator
	slots      chan struct{}
}

// NewPersonBioService wires the service; provider and translator may be nil.
func NewPersonBioService(appCtx context.Context, store PersonBioStore, provider PersonBioProvider, translator PersonBioTranslator) *PersonBioService {
	if appCtx == nil {
		appCtx = context.Background()
	}
	return &PersonBioService{
		appCtx: appCtx, store: store, provider: provider, translator: translator,
		slots: make(chan struct{}, personBioSlots),
	}
}

// Bio is the person's biography for the viewer: localized when there is one,
// the stored English text otherwise. With start set a missing one is looked
// up, and returned if it is ready within personBioWait.
func (s *PersonBioService) Bio(ctx context.Context, person models.Person, filter catalog.AccessFilter, start bool) string {
	language := catalog.PersonBioLanguage(filter)
	if language == "" {
		return person.Bio
	}
	bio, err := s.store.LocalizedBio(ctx, person.ID, language, person.Bio)
	if err != nil {
		slog.WarnContext(ctx, "person biography: read failed", "component", "metadata", "person_id", person.ID, "error", err)
		return person.Bio
	}
	if bio != "" {
		return bio
	}
	if !start {
		return person.Bio
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return person.Bio
	}
	done := make(chan string, 1)
	go func() {
		defer func() { <-s.slots }()
		done <- s.localize(person, language)
	}()
	timer := time.NewTimer(personBioWait)
	defer timer.Stop()
	select {
	case bio = <-done:
		if bio != "" {
			return bio
		}
	case <-timer.C:
	case <-ctx.Done():
	}
	return person.Bio
}

// localize claims, finds and stores the biography. It returns empty when
// another request holds the claim or none was found.
func (s *PersonBioService) localize(person models.Person, language string) string {
	ctx, cancel := context.WithTimeout(s.appCtx, personBioTimeout)
	defer cancel()
	claimed, err := s.store.ClaimBioLocalization(ctx, person.ID, language, person.Bio, personBioLease)
	if err != nil {
		slog.WarnContext(ctx, "person biography: claim failed", "component", "metadata", "person_id", person.ID, "error", err)
		return ""
	}
	if !claimed {
		return ""
	}
	bio, source, retry := s.find(ctx, person, language)
	// An answer that was paid for is stored even when time has run out.
	storeCtx, cancelStore := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelStore()
	if err := s.store.FinishBioLocalization(storeCtx, person.ID, language, person.Bio, bio, source, retry); err != nil {
		slog.WarnContext(ctx, "person biography: store failed", "component", "metadata", "person_id", person.ID, "error", err)
	}
	return bio
}

func (s *PersonBioService) find(ctx context.Context, person models.Person, language string) (bio, source string, retry time.Duration) {
	retry = personBioMissingRetry
	if s.provider != nil {
		found, err := s.provider.ProviderBio(ctx, person, language)
		if err != nil {
			slog.WarnContext(ctx, "person biography: provider lookup failed", "component", "metadata",
				"person_id", person.ID, "language", language, "error", err)
			retry = personBioFailureRetry
		}
		if found = strings.TrimSpace(found); found != "" {
			return found, models.LocalizationSourceProvider, 0
		}
	}
	if s.translator == nil || strings.TrimSpace(person.Bio) == "" {
		return "", "", retry
	}
	translated, err := s.translator.TranslateBio(ctx, person.Name, person.Bio, language)
	if err != nil {
		slog.WarnContext(ctx, "person biography: translation failed", "component", "metadata",
			"person_id", person.ID, "language", language, "error", err)
		return "", "", personBioFailureRetry
	}
	if translated == "" {
		return "", "", retry
	}
	return translated, models.LocalizationSourceAI, 0
}

// ProviderBio implements PersonBioProvider.
func (s *PersonRefreshService) ProviderBio(ctx context.Context, person models.Person, language string) (string, error) {
	if s.pluginResolver == nil || s.pool == nil {
		return "", nil
	}
	providers, err := s.resolveProviders(ctx)
	if err != nil {
		return "", err
	}
	return providerBio(ctx, providers, person, language)
}

// providerBio returns the first biography a provider has in language. Some
// providers answer with their English text when they have no other, so an
// answer counts only if the same provider's English one differs. A stored
// biography that is not the provider's own English text was edited or came
// from elsewhere, and the provider's translation would not match it. A failed
// provider is reported only when no other has the text.
func providerBio(ctx context.Context, providers []Provider, person models.Person, language string) (string, error) {
	base := strings.TrimSpace(person.Bio)
	var failure error
	for _, provider := range providers {
		personProvider, ok := provider.(PersonProvider)
		if !ok {
			continue
		}
		read := func(language string) (string, error) {
			result, err := personProvider.GetPersonDetail(ctx, PersonDetailRequest{
				ProviderIDs: personProviderIDs(person),
				Language:    language,
			})
			if errors.Is(err, ErrPersonDetailUnsupported) || (err != nil && providerDoesNotKnow(err)) || (err == nil && result == nil) {
				return "", nil
			}
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(result.Bio), nil
		}
		localized, err := read(language)
		if err != nil {
			failure = err
			continue
		}
		if localized == "" || localized == base {
			continue
		}
		english, err := read("en")
		if err != nil {
			failure = err
			continue
		}
		if localized != english && (base == "" || base == english) {
			return localized, nil
		}
	}
	return "", failure
}
