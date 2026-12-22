// Package feedsrc parses podcast RSS feeds into episodes.
package feedsrc

import (
	"encoding/xml"
	"fmt"
	"io"
)

type rss struct {
	Channel struct {
		Title string `xml:"title"`
		Items []struct {
			Title     string `xml:"title"`
			GUID      string `xml:"guid"`
			Enclosure struct {
				URL string `xml:"url,attr"`
			} `xml:"enclosure"`
		} `xml:"item"`
	} `xml:"channel"`
}

type ParsedItem struct {
	GUID     string
	Title    string
	AudioURL string
}

type ParsedFeed struct {
	Title string
	Items []ParsedItem
}

func Parse(r io.Reader) (ParsedFeed, error) {
	var doc rss
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return ParsedFeed{}, fmt.Errorf("parse feed: %w", err)
	}
	out := ParsedFeed{Title: doc.Channel.Title}
	for _, item := range doc.Channel.Items {
		guid := item.GUID
		if guid == "" {
			guid = item.Enclosure.URL
		}
		if guid == "" {
			continue // an episode with no stable identity cannot be tracked
		}
		out.Items = append(out.Items, ParsedItem{GUID: guid, Title: item.Title, AudioURL: item.Enclosure.URL})
	}
	return out, nil
}
