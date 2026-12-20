package endpoint

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	ilpostapi "ilpost-podcast-feed/pkg/ilpost_api"
)

type key int

const userKey key = 0

func basicAuth(cookieCache *CookieCache, next appHandler) appHandler {
	return func(w http.ResponseWriter, r *http.Request) *appError {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Please enter your username and password"`)

			return &appError{nil, "unauthorized, missing Authorization header", http.StatusUnauthorized}
		}

		// Check if the header contains "Basic" prefix
		authHeaderParts := strings.SplitN(authHeader, " ", 2)
		if len(authHeaderParts) != 2 || authHeaderParts[0] != "Basic" {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return &appError{nil, "missing Basic prefix in header", http.StatusBadRequest}
		}

		// Decode the base64-encoded username:password
		payload, err := base64.StdEncoding.DecodeString(authHeaderParts[1])
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return &appError{err, "can't decode username:password", http.StatusBadRequest}
		}

		pair := strings.SplitN(string(payload), ":", 2)
		if len(pair) != 2 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Enter username and password"`)
			return &appError{nil, "missing username or password, passed: " + string(payload), http.StatusBadRequest}
		}

		username := pair[0]
		password := pair[1]
		fromChache, cookies := cookieCache.TryGetValidCookie(username)
		if !fromChache {
			cks, err := ilpostapi.Login(username, password)
			if err != nil {
				w.Header().Set("WWW-Authenticate", `Basic realm="`+err.Error()+`"`)
				return &appError{err, "can't decode username:password", http.StatusBadRequest}
			}
			cookies = cks
			cookieCache.Add(username, cookies)
		}

		// Store the username in the context to pass it to the next handler
		ctx := context.WithValue(r.Context(), userKey, cookies)

		return next(w, r.WithContext(ctx))
	}
}

func versionHandler(version string) appHandler {
	return func(w http.ResponseWriter, _ *http.Request) *appError {
		w.Header().Set("Content-Type", "application/json")

		err := json.NewEncoder(w).Encode(map[string]string{"version": version})
		if err != nil {
			return &appError{err, "Can't write response", http.StatusInternalServerError}
		}

		return nil
	}
}

func podcastListHandler(w http.ResponseWriter, _ *http.Request) *appError {
	// The homepage only adds the latest episode dates: fetch it alongside the list
	// and carry on without it if it fails.
	var homepage *ilpostapi.HomepageResponse
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		hp, err := ilpostapi.FetchHomepage()
		if err != nil {
			log.Printf("Can't fetch homepage, podcast list without dates: %s", err)
			return
		}
		homepage = &hp
	}()

	ilpostResponse, err := ilpostapi.FetchPodcastList(nil)
	wg.Wait()
	if err != nil {
		return &appError{err, "Can't fetch podcasts", http.StatusInternalServerError}
	}

	response := buildPodcastList(ilpostResponse, homepage)

	w.Header().Set("Content-Type", "application/json")
	if homepage != nil {
		// don't let browsers keep an incomplete list
		w.Header().Set("Cache-Control", "public, max-age=900")
	}

	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		return &appError{err, "Can't write response", http.StatusInternalServerError}
	}

	return nil
}

// buildPodcastList merges the podcast list with the latest episode dates and the
// archive taken from the homepage (nil if unavailable), newest first. Podcasts
// without a date go last; ties are broken by title. A podcast is archived if the
// homepage lists it in its archive or its cyclicality type is "archiviato": the
// homepage archive may be a capped carousel.
func buildPodcastList(list ilpostapi.PodcastListResponse, homepage *ilpostapi.HomepageResponse) Podcasts {
	lastEpisode := map[string]time.Time{}
	archived := map[string]bool{}

	if homepage != nil {
		for _, section := range homepage.Data {
			switch section.Key {
			case "all_podcasts", "archivio":
				for _, episode := range section.Data {
					slug := episode.Parent.Slug
					if episode.Date.After(lastEpisode[slug]) {
						lastEpisode[slug] = episode.Date
					}
					if section.Key == "archivio" {
						archived[slug] = true
					}
				}
			}
		}
	}

	response := Podcasts{
		Items: []Podcast{},
	}

	for i, podcast := range list.Data {
		if podcast.Title == "" {
			continue
		}

		p := Podcast{
			ID:       i,
			Title:    podcast.Title,
			URL:      podcast.ShareURL,
			Feed:     "/feed?podcast-name=" + podcast.Slug,
			Archived: archived[podcast.Slug] || podcast.Meta.CyclicalityType == "archiviato",
		}

		if date, ok := lastEpisode[podcast.Slug]; ok {
			p.LastEpisode = &date
		}

		response.Items = append(response.Items, p)
	}

	slices.SortStableFunc(response.Items, func(a, b Podcast) int {
		switch {
		case a.LastEpisode != nil && b.LastEpisode == nil:
			return -1
		case a.LastEpisode == nil && b.LastEpisode != nil:
			return 1
		case a.LastEpisode != nil && b.LastEpisode != nil:
			if c := b.LastEpisode.Compare(*a.LastEpisode); c != 0 {
				return c
			}
		}

		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})

	return response
}

func feedHandler(w http.ResponseWriter, r *http.Request) *appError {
	podcastName := r.URL.Query().Get("podcast-name")
	if podcastName == "" {
		return &appError{nil, "missing 'podcast-name' parameter", http.StatusBadRequest}
	}

	// retrieve cookies from context
	cookies, ok := r.Context().Value(userKey).([]*http.Cookie)
	if !ok {
		return &appError{nil, "user not authenticated", http.StatusForbidden}
	}

	episodes, err := ilpostapi.FetchPodcastEpisodes(cookies, podcastName, 1, 20)
	if err != nil {
		return &appError{err, "failed to retrieve episodes", http.StatusBadGateway}
	}

	// create XML response
	xmlResponse := Convert_ilpost_to_RSS(episodes)

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(xml.Header))
	if err != nil {
		return &appError{err, "failed to write XML header", http.StatusInternalServerError}
	}

	// Encode the response as XML
	if err := xml.NewEncoder(w).Encode(xmlResponse); err != nil {
		return &appError{err, "failed to encode XML data", http.StatusInternalServerError}
	}

	return nil
}
