package rss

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

func (rss *RSSFeed) cleanChars() {
	rss.Channel.Title = html.UnescapeString(rss.Channel.Title)
	rss.Channel.Description = html.UnescapeString(rss.Channel.Description)

	for i := range rss.Channel.Item {
		rss.Channel.Item[i].Title =
			html.UnescapeString(rss.Channel.Item[i].Title)
		rss.Channel.Item[i].Description =
			html.UnescapeString(rss.Channel.Item[i].Description)
	}
}

// func (rss *RSSFeed) PrintRssFeed() {
// 	fmt.Printf("Title: %s", rss.Channel.Title)
// 	fmt.Printf("Title: %s", rss.Channel.Link)
// 	fmt.Printf("Title: %s", rss.Channel.Title)
// 	fmt.Printf("Title: %s", rss.Channel.Title)
// }

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	if feedURL == "" {
		return &RSSFeed{}, fmt.Errorf("Missing the feed url\n")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Error creating request: %w\n", err)
	}

	req.Header.Set("User-Agent", "gator")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Request failed: %w\n", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("Error reading body: %w\n", err)
	}

	rss := RSSFeed{}
	xml_err := xml.Unmarshal([]byte(body), &rss)
	if xml_err != nil {
		return &RSSFeed{}, fmt.Errorf("Error unmarshalling body: %w\n", xml_err)
	}

	rss.cleanChars()

	return &rss, nil
}
