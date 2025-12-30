package rss

// struct to define the rss feed
type RSSFeed struct {
	Channel struct{
		Title 			string			`xml:"title"`
		Link 			string			`xml:"link"`
		Description 	string			`xml:"description"`
		Items 			[]RSSItem		`xml:"item"`
	}	`xml:"channel"`
}

// struct to define the posts inside each channel
type RSSItem struct {
	Title			string		`xml:"title"`
	Link			string		`xml:"link"`
	Description		string		`xml:"description"`
	PubDate			string		`xml:"pubDate"`
}
