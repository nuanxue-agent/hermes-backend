// Package notion proxies Notion API to list and read curated digest pages.
// It uses the Notion REST API (v2025-09-03) with an integration token.
package notion

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Document represents a curated digest page from Notion.
type Document struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Created string `json:"created"`
	URL     string `json:"url"`
}

// Client talks to the Notion REST API.
type Client struct {
	apiKey        string
	kotlinParent  string
	androidParent string
	http          *http.Client
}

// NewClient creates a Notion client for curated digest sections.
func NewClient(apiKey, kotlinSectionID, androidSectionID string) *Client {
	return &Client{
		apiKey:        apiKey,
		kotlinParent:  kotlinSectionID,
		androidParent: androidSectionID,
		http:          &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) sectionID(section string) string {
	switch section {
	case "kotlin":
		return c.kotlinParent
	case "android":
		return c.androidParent
	default:
		return ""
	}
}

// Documents lists curated digest pages under a section ("kotlin" or "android").
func (c *Client) Documents(section string) ([]Document, error) {
	parentID := c.sectionID(section)
	if parentID == "" {
		return nil, nil
	}

	req, _ := http.NewRequest("GET",
		fmt.Sprintf("https://api.notion.com/v1/blocks/%s/children?page_size=50", parentID), nil)
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Notion-Version", "2025-09-03")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("notion: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Results []struct {
			Type       string `json:"type"`
			ID         string `json:"id"`
			ChildPage  struct{ Title string } `json:"child_page"`
			CreatedAt  string `json:"created_time"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("notion decode: %w", err)
	}

	var docs []Document
	for _, r := range result.Results {
		if r.Type != "child_page" {
			continue
		}
		docs = append(docs, Document{
			ID:      r.ID,
			Title:   r.ChildPage.Title,
			Created: r.CreatedAt,
			URL:     "https://notion.so/" + dashless(r.ID),
		})
	}
	return docs, nil
}

// Document fetches the full markdown content of a single Notion page.
func (c *Client) Document(id string) (*Document, error) {
	req, _ := http.NewRequest("GET",
		fmt.Sprintf("https://api.notion.com/v1/pages/%s/markdown", id), nil)
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Notion-Version", "2025-09-03")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("notion: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("notion read: %w", err)
	}

	var result struct {
		Markdown string `json:"markdown"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("notion decode: %w", err)
	}

	// Also fetch metadata for title/timestamps
	metaReq, _ := http.NewRequest("GET",
		fmt.Sprintf("https://api.notion.com/v1/pages/%s", id), nil)
	metaReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	metaReq.Header.Set("Notion-Version", "2025-09-03")
	metaResp, err := c.http.Do(metaReq)
	if err != nil {
		return nil, fmt.Errorf("notion meta: %w", err)
	}
	defer metaResp.Body.Close()

	var meta struct {
		CreatedTime string `json:"created_time"`
		Properties  map[string]struct {
			Title []struct {
				Text struct{ Content string } `json:"text"`
			} `json:"title"`
		} `json:"properties"`
	}
	body, _ = io.ReadAll(metaResp.Body)
	json.Unmarshal(body, &meta)

	title := ""
	for _, prop := range meta.Properties {
		if len(prop.Title) > 0 {
			title = prop.Title[0].Text.Content
			break
		}
	}

	return &Document{
		ID:      id,
		Title:   title,
		Content: result.Markdown,
		Created: meta.CreatedTime,
		URL:     "https://notion.so/" + dashless(id),
	}, nil
}

func dashless(id string) string {
	s := ""
	for _, c := range id {
		if c != '-' {
			s += string(c)
		}
	}
	return s
}
