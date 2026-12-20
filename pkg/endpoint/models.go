package endpoint

import (
	"encoding/xml"
	"time"
)

// === RSS Podcast feed structures ===

type RSS struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Content string   `xml:"xmlns:content,attr"`
	Itunes  string   `xml:"xmlns:itunes,attr"`
	Channel Channel  `xml:"channel"`
}

type Channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description CDATA  `xml:"description"`
	Language    string `xml:"language"`
	Generator   string `xml:"generator"`
	Copyright   string `xml:"copyright,omitempty"`

	Subtitle CDATA  `xml:"itunes:subtitle"`
	Summary  CDATA  `xml:"itunes:summary"`
	Author   string `xml:"itunes:author"`
	Block    string `xml:"itunes:block"`
	Explicit string `xml:"itunes:explicit"`
	Image    Image  `xml:"itunes:image"`

	Items []Item `xml:"item"`
}

type Image struct {
	Href string `xml:"href,attr"`
}

type Item struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	PubDate     string    `xml:"pubDate"`
	Guid        string    `xml:"guid"`
	Description string    `xml:"description"`
	Enclosure   Enclosure `xml:"enclosure"`

	ContentEncoded CDATA  `xml:"content:encoded"`
	Duration       string `xml:"itunes:duration"`
	Subtitle       string `xml:"itunes:subtitle"`
	Summary        string `xml:"itunes:summary"`
	Keywords       string `xml:"itunes:keywords"`
	Author         string `xml:"itunes:author"`
	Explicit       string `xml:"itunes:explicit"`
	Block          string `xml:"itunes:block"`
}

type Enclosure struct {
	Url    string `xml:"url,attr"`
	Length string `xml:"length,attr,omitempty"`
	Type   string `xml:"type,attr"`
}

// === Json Podcast list structures ===

// Represents the entire JSON response containing a list of channels.
type Podcasts struct {
	Items []Podcast `json:"items"`
}

// Represents a single podcast with its details.
type Podcast struct {
	ID    int    `json:"id"`    // The unique identifier for the channel
	Title string `json:"title"` // The title of the channel
	URL   string `json:"url"`   // The URL of the channel
	Feed  string `json:"feed"`  // The feed URL of the channel

	LastEpisode *time.Time `json:"last_episode,omitempty"` // Publication date of the latest episode, if known
	Archived    bool       `json:"archived"`               // Il Post lists the podcast in its archive
}
