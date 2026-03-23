// Package reddit provides an HTTP client for the Reddit API using cookie auth.
package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Post represents a Reddit post.
type Post struct {
	ID          string
	Title       string
	SelfText    string
	Score       int
	NumComments int
	Subreddit   string
	CreatedUTC  float64
	URL         string
}

// Client authenticates via a reddit_session browser cookie.
// No OAuth app registration required. Cookie lasts ~6 months.
type Client struct {
	sessionCookie string
	modhash       string
	httpClient    *http.Client
}

// NewClient returns a Client authenticated with a reddit_session cookie.
func NewClient(sessionCookie string) *Client {
	return &Client{
		sessionCookie: sessionCookie,
		httpClient:    &http.Client{Timeout: 15 * time.Second},
	}
}

// addAuth sets the session cookie and User-Agent on every request.
func (c *Client) addAuth(req *http.Request) {
	req.AddCookie(&http.Cookie{Name: "reddit_session", Value: c.sessionCookie})
	req.Header.Set("User-Agent", "KarmaAgent/1.0")
}

// fetchModhash retrieves the CSRF modhash required for write operations.
func (c *Client) fetchModhash() error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"https://www.reddit.com/api/me.json", nil)
	if err != nil {
		return fmt.Errorf("build modhash request: %w", err)
	}
	c.addAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("modhash request: %w", err)
	}
	defer resp.Body.Close()

	var me struct {
		Data struct {
			Modhash string `json:"modhash"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		return fmt.Errorf("decode modhash: %w", err)
	}
	if me.Data.Modhash == "" {
		return fmt.Errorf("empty modhash — session cookie may be expired")
	}
	c.modhash = me.Data.Modhash
	return nil
}

// FetchHotPosts returns hot posts from a subreddit.
func (c *Client) FetchHotPosts(subreddit string, limit int) ([]Post, error) {
	endpoint := fmt.Sprintf("https://www.reddit.com/r/%s/hot.json?limit=%d", subreddit, limit)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	c.addAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch hot posts: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var listing struct {
		Data struct {
			Children []struct {
				Data struct {
					ID          string  `json:"id"`
					Title       string  `json:"title"`
					Selftext    string  `json:"selftext"`
					Score       int     `json:"score"`
					NumComments int     `json:"num_comments"`
					Subreddit   string  `json:"subreddit"`
					CreatedUtc  float64 `json:"created_utc"`
					URL         string  `json:"url"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &listing); err != nil {
		return nil, fmt.Errorf("parse listing: %w", err)
	}

	posts := make([]Post, 0, len(listing.Data.Children))
	for _, child := range listing.Data.Children {
		d := child.Data
		posts = append(posts, Post{
			ID: d.ID, Title: d.Title, SelfText: d.Selftext,
			Score: d.Score, NumComments: d.NumComments,
			Subreddit: d.Subreddit, CreatedUTC: d.CreatedUtc, URL: d.URL,
		})
	}
	return posts, nil
}

// PostComment posts a comment on a Reddit post and returns the new comment ID.
func (c *Client) PostComment(postID, text string) (string, error) {
	if c.modhash == "" {
		if err := c.fetchModhash(); err != nil {
			return "", err
		}
	}

	data := url.Values{}
	data.Set("thing_id", "t3_"+postID)
	data.Set("text", text)
	data.Set("api_type", "json")

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"https://www.reddit.com/api/comment", strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("build comment request: %w", err)
	}
	c.addAuth(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Modhash", c.modhash)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("post comment: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		JSON struct {
			Data struct {
				Things []struct {
					Data struct {
						ID string `json:"id"`
					} `json:"data"`
				} `json:"things"`
			} `json:"data"`
		} `json:"json"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode comment response: %w", err)
	}
	if len(result.JSON.Data.Things) == 0 {
		return "", fmt.Errorf("no comment ID in response")
	}
	return result.JSON.Data.Things[0].Data.ID, nil
}

// GetKarma returns the total karma (comment + link) for the authenticated user.
func (c *Client) GetKarma() (int, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"https://www.reddit.com/api/v1/me.json", nil)
	if err != nil {
		return 0, fmt.Errorf("build me request: %w", err)
	}
	c.addAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("get me: %w", err)
	}
	defer resp.Body.Close()

	var me struct {
		CommentKarma int `json:"comment_karma"`
		LinkKarma    int `json:"link_karma"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		return 0, fmt.Errorf("decode me: %w", err)
	}
	return me.CommentKarma + me.LinkKarma, nil
}
