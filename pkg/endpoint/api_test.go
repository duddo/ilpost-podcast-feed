package endpoint

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	ilpostapi "ilpost-podcast-feed/pkg/ilpost_api"
)

func loadJSON[T any](t *testing.T, path string) T {
	t.Helper()

	var v T
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}

	return v
}

func titles(podcasts Podcasts) []string {
	var out []string
	for _, p := range podcasts.Items {
		out = append(out, p.Title)
	}

	return out
}

func TestBuildPodcastList(t *testing.T) {
	list := loadJSON[ilpostapi.PodcastListResponse](t, "testdata/podcast_list.json")
	homepage := loadJSON[ilpostapi.HomepageResponse](t, "testdata/homepage.json")

	got := buildPodcastList(list, &homepage)

	// newest first, same date by title, podcasts without date last, untitled skipped;
	// sections other than all_podcasts/archivio are ignored
	want := []string{"Morning", "Alfa Stesso Giorno", "Beta Stesso Giorno", "Archiviato", "Zeta Vecchio", "Senza Data"}
	if !slices.Equal(titles(got), want) {
		t.Fatalf("order = %v, want %v", titles(got), want)
	}

	// archived from the homepage archive or from the cyclicality type
	for _, p := range got.Items {
		if p.Archived != (p.Title == "Archiviato" || p.Title == "Zeta Vecchio") {
			t.Errorf("%s: archived = %v", p.Title, p.Archived)
		}
		if (p.LastEpisode == nil) != (p.Title == "Senza Data") {
			t.Errorf("%s: last_episode = %v", p.Title, p.LastEpisode)
		}
	}

	if got.Items[0].LastEpisode.Format("2006-01-02") != "2026-12-19" {
		t.Errorf("Morning last_episode = %v", got.Items[0].LastEpisode)
	}
}

func TestBuildPodcastListWithoutHomepage(t *testing.T) {
	list := loadJSON[ilpostapi.PodcastListResponse](t, "testdata/podcast_list.json")

	got := buildPodcastList(list, nil)

	want := []string{"Alfa Stesso Giorno", "Archiviato", "Beta Stesso Giorno", "Morning", "Senza Data", "Zeta Vecchio"}
	if !slices.Equal(titles(got), want) {
		t.Fatalf("order = %v, want %v", titles(got), want)
	}

	// without the homepage only the cyclicality type marks a podcast as archived
	for _, p := range got.Items {
		if p.LastEpisode != nil {
			t.Errorf("%s: last_episode = %v", p.Title, p.LastEpisode)
		}
		if p.Archived != (p.Title == "Zeta Vecchio") {
			t.Errorf("%s: archived = %v", p.Title, p.Archived)
		}
	}
}
