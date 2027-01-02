package metadata

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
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
	// personBioWarmSlots is how many more it localizes ahead of a view, for
	// the cast of an opened title. Views have slots of their own, so warming
	// never makes one answer in English.
	personBioWarmSlots = 4
	// personBioWarmTitles is how many titles may have cast waiting. Opening
	// another one meanwhile warms nothing.
	personBioWarmTitles = 4
	// personBioWarmCast is how many of a title's cast are warmed: about the
	// ones its page shows first.
	personBioWarmCast = 10

	// Titles added within personBioRecent have everyone they credit localized
	// without a view, a batch at a time. The window is days, not minutes,
	// because the English biography of a new person often arrives well after
	// the title.
	personBioRecent         = 7 * 24 * time.Hour
	personBioRecentInterval = 5 * time.Minute
	personBioRecentBatch    = 40
	// personBioRecentMisses in a row end a batch: the provider is failing or
	// AI translation is off.
	personBioRecentMisses = 3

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
	PeopleMissingBio(ctx context.Context, ids []int64, language string) ([]models.Person, error)
	RecentCreditsMissingBio(ctx context.Context, since time.Time, limit int) ([]catalog.PersonBioWant, error)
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
// up when a viewer opens the person, and ahead of that for the leading cast of
// a title a viewer opens and for everyone credited on a title that a library
// that translates its metadata gained.
type PersonBioService struct {
	appCtx     context.Context //nolint:containedctx // localizations outlive the request that started them
	store      PersonBioStore
	provider   PersonBioProvider
	translator PersonBioTranslator
	slots      chan struct{}
	warmSlots  chan struct{}
	warmTitles chan struct{}

	// running holds this node's localizations in progress, so a view of a
	// person who is being warmed waits for that result.
	mu      sync.Mutex
	running map[personBioKey]*personBioRun
}

type personBioKey struct {
	id       int64
	language string
}

// personBioRun is one localization; bio is set once done is closed.
type personBioRun struct {
	done chan struct{}
	bio  string
}

// NewPersonBioService wires the service; provider and translator may be nil.
func NewPersonBioService(appCtx context.Context, store PersonBioStore, provider PersonBioProvider, translator PersonBioTranslator) *PersonBioService {
	if appCtx == nil {
		appCtx = context.Background()
	}
	return &PersonBioService{
		appCtx: appCtx, store: store, provider: provider, translator: translator,
		slots:      make(chan struct{}, personBioSlots),
		warmSlots:  make(chan struct{}, personBioWarmSlots),
		warmTitles: make(chan struct{}, personBioWarmTitles),
		running:    map[personBioKey]*personBioRun{},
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
	run := s.viewRun(person, language)
	if run == nil {
		return person.Bio
	}
	timer := time.NewTimer(personBioWait)
	defer timer.Stop()
	select {
	case <-run.done:
		if run.bio != "" {
			return run.bio
		}
	case <-timer.C:
	case <-ctx.Done():
	}
	return person.Bio
}

// Warm localizes, in the background, the missing biographies of the leading
// cast of a title the viewer opened. cast is in billing order. People without
// a stored biography are left to their own page.
func (s *PersonBioService) Warm(cast []int64, filter catalog.AccessFilter) {
	language := catalog.PersonBioLanguage(filter)
	if language == "" || len(cast) == 0 {
		return
	}
	select {
	case s.warmTitles <- struct{}{}:
	default:
		return
	}
	ids := slices.Clone(cast[:min(len(cast), personBioWarmCast)])
	go func() {
		defer func() { <-s.warmTitles }()
		readCtx, cancel := context.WithTimeout(s.appCtx, 10*time.Second)
		defer cancel()
		people, err := s.store.PeopleMissingBio(readCtx, ids, language)
		if err != nil {
			slog.WarnContext(readCtx, "person biography: cast read failed", "component", "metadata", "error", err)
			return
		}
		var wg sync.WaitGroup
		defer wg.Wait()
		for _, person := range people {
			select {
			case s.warmSlots <- struct{}{}:
			case <-s.appCtx.Done():
				return
			}
			wg.Go(func() {
				defer func() { <-s.warmSlots }()
				if run, started := s.join(person, language); started {
					s.finish(run, person, language)
				}
			})
		}
	}()
}

// RunRecentCredits localizes the people credited on newly added titles until ctx
// ends, in libraries that translate metadata automatically. Every node may run
// it: a person is claimed by one at a time.
func (s *PersonBioService) RunRecentCredits(ctx context.Context) {
	ticker := time.NewTicker(personBioRecentInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.localizeRecentCredits(ctx)
		}
	}
}

func (s *PersonBioService) localizeRecentCredits(ctx context.Context) {
	wants, err := s.store.RecentCreditsMissingBio(ctx, time.Now().Add(-personBioRecent), personBioRecentBatch)
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "person biography: recent credits read failed", "component", "metadata", "error", err)
		}
		return
	}
	misses, stored := 0, 0
	for _, want := range wants {
		if ctx.Err() != nil || misses >= personBioRecentMisses {
			break
		}
		run, started := s.join(want.Person, want.Language)
		if !started {
			continue
		}
		s.finish(run, want.Person, want.Language)
		if run.bio == "" {
			misses++
			continue
		}
		misses = 0
		stored++
	}
	if len(wants) > 0 {
		slog.InfoContext(ctx, "person biography: recent credits localized", "component", "metadata", "due", len(wants), "stored", stored)
	}
}

// viewRun returns the person's localization in progress, or starts one. It is
// nil when every view slot is taken.
func (s *PersonBioService) viewRun(person models.Person, language string) *personBioRun {
	s.mu.Lock()
	run := s.running[personBioKey{person.ID, language}]
	s.mu.Unlock()
	if run != nil {
		return run
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return nil
	}
	run, started := s.join(person, language)
	if !started {
		<-s.slots
		return run
	}
	go func() {
		defer func() { <-s.slots }()
		s.finish(run, person, language)
	}()
	return run
}

// join returns the person's localization in progress, or registers a new one
// the caller must finish.
func (s *PersonBioService) join(person models.Person, language string) (run *personBioRun, started bool) {
	key := personBioKey{person.ID, language}
	s.mu.Lock()
	defer s.mu.Unlock()
	if run := s.running[key]; run != nil {
		return run, false
	}
	run = &personBioRun{done: make(chan struct{})}
	s.running[key] = run
	return run, true
}

func (s *PersonBioService) finish(run *personBioRun, person models.Person, language string) {
	defer func() {
		s.mu.Lock()
		delete(s.running, personBioKey{person.ID, language})
		s.mu.Unlock()
		close(run.done)
	}()
	run.bio = s.localize(person, language)
}

// localize claims, finds and stores the biography. It returns empty when
// another node is working on it or none was found.
func (s *PersonBioService) localize(person models.Person, language string) string {
	ctx, cancel := context.WithTimeout(s.appCtx, personBioTimeout)
	defer cancel()
	claimed, err := s.store.ClaimBioLocalization(ctx, person.ID, language, person.Bio, personBioLease)
	if err != nil {
		slog.WarnContext(ctx, "person biography: claim failed", "component", "metadata", "person_id", person.ID, "error", err)
		return ""
	}
	if !claimed {
		// It may have been stored since the caller found it missing.
		bio, err := s.store.LocalizedBio(ctx, person.ID, language, person.Bio)
		if err != nil {
			return ""
		}
		return bio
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
