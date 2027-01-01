package newsletter

import "testing"

// The email says "watched: 3 movies", so a movie that was only started must
// not count, while its time and its place among the recent titles stay.
func TestSummarizePlaysCountsOnlyFinishedTitles(t *testing.T) {
	st := summarizePlays([]Play{
		{MediaItemID: "m1", MediaTitle: "Finished", MediaType: "movie", EndedAt: "2027-01-01T10:00:00Z", Completed: true, WatchedSeconds: 6000},
		{MediaItemID: "m2", MediaTitle: "Started", MediaType: "movie", EndedAt: "2027-01-01T12:00:00Z", WatchedSeconds: 600},
		{MediaItemID: "e1", MediaTitle: "One", MediaType: "episode", SeriesTitle: "Show A", EndedAt: "2027-01-01T13:00:00Z", Completed: true, WatchedSeconds: 1200},
		{MediaItemID: "e2", MediaTitle: "Two", MediaType: "episode", SeriesTitle: "Show B", EndedAt: "2027-01-01T14:00:00Z", WatchedSeconds: 300},
		{MediaItemID: "e3", MediaTitle: "Three", MediaType: "episode", SeriesTitle: "Show B", EndedAt: "2027-01-01T15:00:00Z", WatchedSeconds: 300},
	})
	if st.Movies != 1 || st.Episodes != 1 || st.TopShow != "Show A" || st.TopShowEpisodes != 1 {
		t.Errorf("watched = %d movies, %d episodes, top show %q (%d)", st.Movies, st.Episodes, st.TopShow, st.TopShowEpisodes)
	}
	if st.Seconds != 8400 || len(st.Recent) != 4 {
		t.Errorf("seconds = %v, recent = %v", st.Seconds, st.Recent)
	}
}
