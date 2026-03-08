package reddit

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"time"
)

const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

type Post struct {
	Sub       string  `json:"sub"`
	Title     string  `json:"title"`
	SelfText  string  `json:"selftext"`
	Ups       int     `json:"ups"`
	Comments  int     `json:"num_comments"`
	Permalink string  `json:"permalink"`
	URL       string  `json:"url"`
	Created   float64 `json:"created_utc"`
}

type Comment struct {
	Body  string `json:"body"`
	Score int    `json:"score"`
}

// Use curl to bypass Reddit's TLS fingerprinting (Go's net/http gets blocked)
func fetchJSON(rawURL string) ([]byte, error) {
	maxRetries := 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		cmd := exec.Command("curl", "-s", "--max-time", "15",
			"-H", "User-Agent: "+userAgent,
			rawURL,
		)
		out, err := cmd.Output()
		if err != nil {
			if attempt < maxRetries-1 {
				time.Sleep(time.Duration(2*(attempt+1)) * time.Second)
				continue
			}
			return nil, fmt.Errorf("curl failed: %v", err)
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("empty response")
		}
		// Check for rate limit (Reddit returns HTML error page)
		if len(out) > 0 && out[0] != '{' && out[0] != '[' {
			if attempt < maxRetries-1 {
				time.Sleep(time.Duration(3*(attempt+1)) * time.Second)
				continue
			}
			return nil, fmt.Errorf("rate limited")
		}
		return out, nil
	}
	return nil, fmt.Errorf("failed after %d retries", maxRetries)
}

// FetchPosts gets top/hot posts from a subreddit
func FetchPosts(sub, sort, period string, limit int) ([]Post, error) {
	rawURL := fmt.Sprintf("https://www.reddit.com/r/%s/%s.json?t=%s&limit=%d", sub, sort, period, limit)
	body, err := fetchJSON(rawURL)
	if err != nil {
		return nil, err
	}

	var listing struct {
		Data struct {
			Children []struct {
				Data Post `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &listing); err != nil {
		return nil, err
	}

	posts := make([]Post, 0, len(listing.Data.Children))
	for _, c := range listing.Data.Children {
		p := c.Data
		p.Sub = sub
		p.URL = "https://reddit.com" + p.Permalink
		posts = append(posts, p)
	}
	return posts, nil
}

// SearchSub searches within a subreddit
func SearchSub(sub, query, period string, limit int) ([]Post, error) {
	rawURL := fmt.Sprintf(
		"https://www.reddit.com/r/%s/search.json?q=%s&restrict_sr=on&sort=relevance&t=%s&limit=%d",
		sub, url.QueryEscape(query), period, limit,
	)
	body, err := fetchJSON(rawURL)
	if err != nil {
		return nil, err
	}

	var listing struct {
		Data struct {
			Children []struct {
				Data Post `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &listing); err != nil {
		return nil, err
	}

	posts := make([]Post, 0, len(listing.Data.Children))
	for _, c := range listing.Data.Children {
		p := c.Data
		p.Sub = sub
		p.URL = "https://reddit.com" + p.Permalink
		posts = append(posts, p)
	}
	return posts, nil
}

// FetchComments gets top comments for a post
func FetchComments(permalink string, limit int) ([]Comment, error) {
	rawURL := fmt.Sprintf("https://www.reddit.com%s.json?limit=%d&sort=top&depth=1", permalink, limit)
	body, err := fetchJSON(rawURL)
	if err != nil {
		return nil, err
	}

	var data []struct {
		Data struct {
			Children []struct {
				Kind string `json:"kind"`
				Data struct {
					Body  string `json:"body"`
					Score int    `json:"score"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	if len(data) < 2 {
		return nil, nil
	}

	var comments []Comment
	for _, c := range data[1].Data.Children {
		if c.Kind != "t1" || c.Data.Score < 2 {
			continue
		}
		body := c.Data.Body
		if len(body) > 500 {
			body = body[:500]
		}
		comments = append(comments, Comment{Body: body, Score: c.Data.Score})
	}
	return comments, nil
}
