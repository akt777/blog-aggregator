package rss

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"html"
)

// function FetchFeed creates an new rewuest with context to a feed url
// returns a RSSFeed struct and an error if any
func FetchFeed(ctx context.Context, feedUrl string) (*RSSFeed, error) {
	var feed RSSFeed
	req, err := http.NewRequestWithContext(ctx, "GET", feedUrl, nil)
	if err != nil {
		return nil, err
	}
	response, err := makeRequest(req)
	if err != nil {
		return nil, err
	}
	if err := parseResponse(response, &feed); err != nil {
		return nil, err
	}
	unescapeFeed(&feed)
	return &feed, nil
}

// function makeRequest creates a new client and sends a request
// it takes a pointer to a http.Reques as a parameter
// returns a pointer to http.Response and an error if any
func makeRequest(req *http.Request) (*http.Response, error) {
	client := http.Client{}
	req.Header.Set("User-Agent", "gator")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// function parseResponse unmarshals a http.response to a given struct
// it takes a pointer to a http.Response and RSSFeed as parameters
// returns an error if any
func parseResponse(r *http.Response, feed *RSSFeed) error {
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if err := xml.Unmarshal(data, feed); err != nil {
		return err
	}
	return nil
}

// function unescapeFeed removes unwanted html tags from a given struct
// it takes a pointer to a RSSFeed as a paramter
func unescapeFeed(feed *RSSFeed) {
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Items {
		feed.Channel.Items[i].Title = html.UnescapeString(feed.Channel.Items[i].Title)
		feed.Channel.Items[i].Description = html.UnescapeString(feed.Channel.Items[i].Description)
	}
}