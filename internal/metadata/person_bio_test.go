package metadata

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Silo-Server/silo-server/internal/catalog"
	"github.com/Silo-Server/silo-server/internal/models"
)

// bioProviderStub answers person lookups with the biography of a language and,
// like TVDB, with fallback when it has none.
type bioProviderStub struct {
	bios     map[string]string
	fallback string
}

func (p bioProviderStub) Slug() string { return "stub" }
func (p bioProviderStub) Name() string { return "Stub" }
func (p bioProviderStub) GetPersonDetail(_ context.Context, req PersonDetailRequest) (*PersonDetailResult, error) {
	bio, ok := p.bios[req.Language]
	if !ok {
		bio = p.fallback
	}
	return &PersonDetailResult{Bio: bio}, nil
}

func TestProviderBioRejectsEnglishFallbackAndEditedBase(t *testing.T) {
	const english, polish = "An actor.", "Aktor."
	for name, tc := range map[string]struct {
		base     string
		provider bioProviderStub
		want     string
	}{
		"own translation":              {english, bioProviderStub{bios: map[string]string{"en": english, "pl": polish}}, polish},
		"no stored biography":          {"", bioProviderStub{bios: map[string]string{"pl": polish}}, polish},
		"English fallback":             {"", bioProviderStub{fallback: english}, ""},
		"fallback differs from stored": {"Another source.", bioProviderStub{fallback: english}, ""},
		"stored text was edited":       {"Edited by an admin.", bioProviderStub{bios: map[string]string{"en": english, "pl": polish}}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := providerBio(t.Context(), []Provider{tc.provider}, models.Person{ID: 1, TmdbID: "1", Bio: tc.base}, "pl")
			if err != nil || got != tc.want {
				t.Fatalf("providerBio = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

type bioStoreStub struct {
	stored  string
	source  string
	claimed bool
}

func (s *bioStoreStub) LocalizedBio(context.Context, int64, string, string) (string, error) {
	return s.stored, nil
}

func (s *bioStoreStub) ClaimBioLocalization(context.Context, int64, string, string, time.Duration) (bool, error) {
	s.claimed = true
	return true, nil
}

func (s *bioStoreStub) FinishBioLocalization(_ context.Context, _ int64, _, _, bio, source string, _ time.Duration) error {
	s.stored, s.source = bio, source
	return nil
}

func (s *bioStoreStub) PeopleMissingBio(_ context.Context, ids []int64, _ string) ([]models.Person, error) {
	people := make([]models.Person, len(ids))
	for i, id := range ids {
		people[i] = models.Person{ID: id, Name: "Example", Bio: "An actor."}
	}
	return people, nil
}

func (s *bioStoreStub) RecentCreditsMissingBio(context.Context, time.Time, int) ([]catalog.PersonBioWant, error) {
	wants := make([]catalog.PersonBioWant, 10)
	for i := range wants {
		wants[i] = catalog.PersonBioWant{Person: models.Person{ID: int64(i + 1), Bio: "An actor."}, Language: "pl"}
	}
	return wants, nil
}

type countingBioTranslator struct {
	calls int
	err   error
}

func (c *countingBioTranslator) TranslateBio(context.Context, string, string, string) (string, error) {
	c.calls++
	return "Aktor.", c.err
}

// New titles must not send a failing AI provider a whole batch every tick.
func TestRecentCreditsStopWhenTranslationFails(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want int
	}{
		"working": {nil, 10},
		"failing": {errors.New("provider down"), personBioRecentMisses},
	} {
		t.Run(name, func(t *testing.T) {
			translator := &countingBioTranslator{err: tc.err}
			NewPersonBioService(t.Context(), &bioStoreStub{}, nil, translator).localizeRecentCredits(t.Context())
			if translator.calls != tc.want {
				t.Fatalf("translated %d, want %d", translator.calls, tc.want)
			}
		})
	}
}

type bioTranslatorStub struct{}

func (bioTranslatorStub) TranslateBio(_ context.Context, _, bio, language string) (string, error) {
	return language + ": " + bio, nil
}

func TestPersonBioTranslatesOnlyForAViewInAnotherLanguage(t *testing.T) {
	person := models.Person{ID: 1, Name: "Example", Bio: "An actor."}
	for name, tc := range map[string]struct {
		language string
		start    bool
		want     string
	}{
		"view":             {"pl", true, "pl: An actor."},
		"prefetch":         {"pl", false, "An actor."},
		"English profile":  {"en-GB", true, "An actor."},
		"no language set":  {"", true, "An actor."},
		"original wording": {"x-silo-original", true, "An actor."},
	} {
		t.Run(name, func(t *testing.T) {
			store := &bioStoreStub{}
			svc := NewPersonBioService(t.Context(), store, nil, bioTranslatorStub{})
			got := svc.Bio(t.Context(), person, catalog.AccessFilter{ProfilePreferredLanguage: tc.language}, tc.start)
			if got != tc.want {
				t.Fatalf("Bio = %q, want %q", got, tc.want)
			}
			if translated := tc.want != person.Bio; store.claimed != translated || (translated && store.source != models.LocalizationSourceAI) {
				t.Fatalf("claimed = %v, source = %q", store.claimed, store.source)
			}
		})
	}
}

// blockingBioTranslator answers once released and counts its calls.
type blockingBioTranslator struct {
	started chan struct{}
	release chan struct{}
}

func (b blockingBioTranslator) TranslateBio(_ context.Context, _, bio, language string) (string, error) {
	b.started <- struct{}{}
	<-b.release
	return language + ": " + bio, nil
}

// A viewer who opens a person while the title they came from is still warming
// must get that translation, not the English text or a second paid one.
func TestPersonBioViewJoinsAWarmingRun(t *testing.T) {
	translator := blockingBioTranslator{started: make(chan struct{}, 2), release: make(chan struct{})}
	svc := NewPersonBioService(t.Context(), &bioStoreStub{}, nil, translator)
	filter := catalog.AccessFilter{ProfilePreferredLanguage: "pl"}
	svc.Warm([]int64{1}, filter)
	<-translator.started

	run := svc.viewRun(models.Person{ID: 1, Name: "Example", Bio: "An actor."}, "pl")
	close(translator.release)
	<-run.done
	if run.bio != "pl: An actor." {
		t.Fatalf("bio = %q", run.bio)
	}
	if len(translator.started) != 0 {
		t.Fatal("the view started a second translation")
	}
}
