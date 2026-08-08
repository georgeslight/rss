package feed

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type AtomFeed struct {
	Title   string      `xml:"title"`
	Links   []AtomLink  `xml:"link"`
	Entries []AtomEntry `xml:"entry"`
}

type AtomEntry struct {
	Title     string     `xml:"title"`
	Links     []AtomLink `xml:"link"`
	Summary   string     `xml:"summary"`
	Content   string     `xml:"content"`
	Updated   string     `xml:"updated"`
	Published string     `xml:"published"`
}

type AtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

type FeedItem struct {
	Title       string
	Link        string
	Description string
	PubDate     string
}

type Feed struct {
	Title       string
	Link        string
	Description string
	Items       []FeedItem
}

func FetchFeed(ctx context.Context, feedURL string) (*Feed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("User-Agent", "gator")
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var rss RSSFeed
	if err := xml.Unmarshal(data, &rss); err != nil {
		return nil, err
	}
	if rss.Channel.Title != "" || len(rss.Channel.Item) > 0 {
		return rssToFeed(&rss), nil
	}

	var atom AtomFeed
	if err := xml.Unmarshal(data, &atom); err != nil {
		return nil, err
	}
	if atom.Title != "" || len(atom.Entries) > 0 {
		return atomToFeed(&atom), nil
	}

	return nil, fmt.Errorf("unsupported feed format: %s", feedURL)
}

func rssToFeed(rss *RSSFeed) *Feed {
	f := &Feed{
		Title:       html.UnescapeString(rss.Channel.Title),
		Link:        rss.Channel.Link,
		Description: html.UnescapeString(rss.Channel.Description),
	}
	for _, item := range rss.Channel.Item {
		f.Items = append(f.Items, FeedItem{
			Title:       html.UnescapeString(item.Title),
			Link:        item.Link,
			Description: html.UnescapeString(item.Description),
			PubDate:     item.PubDate,
		})
	}
	return f
}

func atomToFeed(atom *AtomFeed) *Feed {
	f := &Feed{Title: html.UnescapeString(atom.Title)}
	for _, link := range atom.Links {
		if link.Rel == "alternate" || link.Rel == "" {
			f.Link = link.Href
			break
		}
	}
	for _, entry := range atom.Entries {
		description := entry.Summary
		if description == "" {
			description = entry.Content
		}
		pubDate := entry.Published
		if pubDate == "" {
			pubDate = entry.Updated
		}
		link := ""
		for _, l := range entry.Links {
			if l.Rel == "alternate" || l.Rel == "" {
				link = l.Href
				break
			}
		}
		f.Items = append(f.Items, FeedItem{
			Title:       html.UnescapeString(entry.Title),
			Link:        link,
			Description: html.UnescapeString(description),
			PubDate:     pubDate,
		})
	}
	return f
}
