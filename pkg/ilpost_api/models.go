package ilpostapi

import "time"

// === list ===
type Podcast struct {
	Author      string      `json:"author"`
	Count       int         `json:"count"`
	Description string      `json:"description"`
	ID          int         `json:"id"`
	Image       string      `json:"image"`
	ImageWeb    string      `json:"image_web"`
	Object      string      `json:"object"`
	ShareURL    string      `json:"share_url"`
	Slug        string      `json:"slug"`
	Title       string      `json:"title"`
	Meta        PodcastMeta `json:"meta"`
}

// PodcastMeta maps only the fields of the podcast meta we use.
type PodcastMeta struct {
	CyclicalityType string `json:"cyclicalitytype"` // e.g. "periodico", "monografico", "archiviato"
}

type PodcastListResponse struct {
	Data []Podcast `json:"data"`
}

// === episodes ===
type PodcastEpisodesResponse struct {
	Head Head   `json:"head"`
	Data []Data `json:"data"`
}

type Head struct {
	ExecTime float64  `json:"exec_time"`
	Status   int      `json:"status"`
	Data     MetaData `json:"data"`
}

type MetaData struct {
	Total int `json:"total"`
	Pg    int `json:"pg"`
	Hits  int `json:"hits"`
}

type Data struct {
	ID            int     `json:"id"`
	Author        string  `json:"author"`
	Title         string  `json:"title"`
	Click         string  `json:"_click"`
	Summary       *string `json:"summary"`
	ContentHTML   string  `json:"content_html"`
	Image         string  `json:"image"`
	ImageWeb      string  `json:"image_web"`
	Object        string  `json:"object"`
	Milliseconds  int     `json:"milliseconds"`
	Minutes       int     `json:"minutes"`
	Special       int     `json:"special"`
	ShareURL      string  `json:"share_url"`
	Slug          string  `json:"slug"`
	FullSlug      string  `json:"full_slug"`
	URL           string  `json:"url"`
	EpisodeRawURL string  `json:"episode_raw_url"`
	//	Meta          Meta      `json:"meta"`
	AccessLevel string    `json:"access_level"`
	Timestamp   int64     `json:"timestamp"`
	Date        time.Time `json:"date"`
	DateString  *string   `json:"date_string"`
	Gift        bool      `json:"gift"`
	Parent      Parent    `json:"parent"`
	QueueList   *string   `json:"queue_list"`
}

type Parent struct {
	ID          int    `json:"id"`
	Author      string `json:"author"`
	Description string `json:"description"`
	Title       string `json:"title"`
	Image       string `json:"image"`
	ImageWeb    string `json:"image_web"`
	Object      string `json:"object"`
	Slug        string `json:"slug"`
	//	Meta        Meta   `json:"meta"`
	AccessLevel string `json:"access_level"`
}

type Meta struct {
	Order            int    `json:"order"`
	BackgroundColor  string `json:"background_color"`
	Gift             int    `json:"gift,omitempty"`
	GiftAll          int    `json:"gift_all,omitempty"`
	PushNotification int    `json:"pushnotification,omitempty"`
	Chronological    int    `json:"chronological,omitempty"`
	Robot            string `json:"robot,omitempty"`
	Sponsored        int    `json:"sponsored,omitempty"`
	Cyclicality      string `json:"cyclicality,omitempty"`
	Evidenza         string `json:"evidenza,omitempty"`
	CyclicalityType  string `json:"cyclicalitytype,omitempty"`
}

// === homepage (bff/hp) ===

// HomepageResponse is the response of /podcast/v1/bff/hp, the endpoint that
// backs the home screen of the Il Post app. Only the fields we need are mapped.
type HomepageResponse struct {
	Data []HomepageSection `json:"data"`
}

// HomepageSection is a block of the home screen, identified by Key
// (e.g. "all_podcasts", "archivio").
type HomepageSection struct {
	Key  string            `json:"key"`
	Data []HomepageEpisode `json:"data"`
}

type HomepageEpisode struct {
	Date   time.Time      `json:"date"`
	Parent HomepageParent `json:"parent"`
}

type HomepageParent struct {
	Slug string `json:"slug"`
}
