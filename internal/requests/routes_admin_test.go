package requests

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
)

func TestRouteAdministrationRequiresAdmin(t *testing.T) {
	svc := newTestService(newFakeStore())
	member := Viewer{UserID: 2}
	if _, err := svc.ListRoutesAdmin(context.Background(), member); !errors.Is(err, ErrForbidden) {
		t.Fatalf("list: err = %v", err)
	}
	if _, err := svc.CreateRoute(context.Background(), member, Route{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("create: err = %v", err)
	}
	if _, err := svc.PreviewRoute(context.Background(), member, MediaTypeMovie, 1, 0); !errors.Is(err, ErrForbidden) {
		t.Fatalf("preview: err = %v", err)
	}
}

// A setup whose only server is marked 4K keeps it in Everything else's 4K
// slot; rules can still be added, and saving that fallback is valid.
func TestRulesAllowedWithFourKOnlyFallback(t *testing.T) {
	store := newFakeStore()
	in := routerInst("radarr-4k")
	in.PluginConfig = map[string]any{"service_kind": "radarr", "root_folder": "/movies", "is_4k": true}
	in.SupportedMediaTypes = []string{"movie"}
	store.integrations = append(store.integrations, in)
	fallback := Route{ID: FallbackRouteID(MediaTypeMovie), MediaType: MediaTypeMovie, Position: 1000,
		Name: fallbackRouteName, Enabled: true, IsFallback: true,
		UHD: RouteDestination{IntegrationID: "radarr-4k"}}
	store.routes = []Route{fallback}
	svc := newTestServiceWithTMDB(store, &fakeTMDBClient{})

	if err := svc.validateRoute(context.Background(), &fallback); err != nil {
		t.Fatalf("4K-only fallback: %v", err)
	}
	rule := Route{MediaType: MediaTypeMovie, Name: "Animation", Enabled: true,
		Conditions: RouteConditions{GenreIDs: []int{16}},
		UHD:        RouteDestination{IntegrationID: "radarr-4k", Overrides: map[string]any{"quality_profile_id": 13}}}
	if _, err := svc.CreateRoute(context.Background(), routeAdmin, rule); err != nil {
		t.Fatalf("create rule with 4K-only fallback: %v", err)
	}

	empty := fallback
	empty.UHD = RouteDestination{}
	if err := svc.validateRoute(context.Background(), &empty); err == nil {
		t.Fatal("fallback with no server: want a validation error")
	}
}

// fakeRouteStore adds the route calls a rule update makes.
type fakeRouteStore struct {
	*fakeStore
	RouteStore
	saved Route
}

func (f fakeRouteStore) GetRoute(context.Context, string) (*Route, error) { return &f.saved, nil }

func (f fakeRouteStore) SaveRouteConditional(_ context.Context, route Route, _ int64) (*Route, error) {
	return &route, nil
}

// A rule can't gain a condition its media type never has, but one saved with it
// before that was checked can still be switched off or edited.
func TestRouteConditionsFitTheMediaType(t *testing.T) {
	oldRule := Route{ID: "rule", MediaType: MediaTypeMovie, Conditions: RouteConditions{NetworkIDs: []int{49, 213}}}
	for _, tc := range []struct {
		name       string
		saved      Route
		conditions RouteConditions
		refused    []string
	}{
		{name: "saved networks kept", saved: oldRule, conditions: RouteConditions{NetworkIDs: []int{213, 49, 49}}},
		{name: "networks on a movie rule", saved: oldRule,
			conditions: RouteConditions{NetworkIDs: []int{49, 50}, ExcludeNetworkIDs: []int{213}},
			refused:    []string{"conditions.exclude_network_ids", "conditions.network_ids"}},
		{name: "studios on a series rule", saved: Route{ID: "rule", MediaType: MediaTypeSeries},
			conditions: RouteConditions{CompanyIDs: []int{3}, ExcludeCompanyIDs: []int{4}},
			refused:    []string{"conditions.company_ids", "conditions.exclude_company_ids"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newFakeStore()
			svc := newTestService(store)
			svc.store = fakeRouteStore{fakeStore: store, saved: tc.saved}
			_, err := svc.UpdateRouteConditional(context.Background(), Viewer{UserID: 1, IsAdmin: true},
				Route{ID: "rule", Name: "HBO", SkipUHD: true, Conditions: tc.conditions}, 1)
			var fields map[string]string
			if refused, ok := errors.AsType[*ValidationError](err); ok {
				fields = refused.FieldErrors
			} else if err != nil {
				t.Fatal(err)
			}
			if got := slices.Sorted(maps.Keys(fields)); !slices.Equal(got, tc.refused) {
				t.Fatalf("refused fields = %v, want %v", got, tc.refused)
			}
		})
	}
}
