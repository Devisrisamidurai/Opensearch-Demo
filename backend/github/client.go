package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

type Repository struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	FullName    string   `json:"full_name"`
	Description string   `json:"description"`
	Language    string   `json:"language"`
	Stars       int      `json:"stargazers_count"`
	Forks       int      `json:"forks_count"`
	Topics      []string `json:"topics"`
	HTMLURL     string   `json:"html_url"`
	Owner       string   `json:"owner_login"`
	CreatedAt   string   `json:"created_at"`
}

type searchResponse struct {
	Items []struct {
		ID          int64    `json:"id"`
		Name        string   `json:"name"`
		FullName    string   `json:"full_name"`
		Description *string  `json:"description"`
		Language    *string  `json:"language"`
		Stars       int      `json:"stargazers_count"`
		Forks       int      `json:"forks_count"`
		Topics      []string `json:"topics"`
		HTMLURL     string   `json:"html_url"`
		Owner       struct {
			Login string `json:"login"`
		} `json:"owner"`
		CreatedAt string `json:"created_at"`
	} `json:"items"`
}

type Client struct {
	httpClient *http.Client
	token      string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		token:      os.Getenv("GITHUB_TOKEN"),
	}
}

func (c *Client) SearchRepositories(query string, perPage, page int) ([]Repository, error) {
	apiURL := fmt.Sprintf(
		"https://api.github.com/search/repositories?q=%s&sort=stars&order=desc&per_page=%d&page=%d",
		url.QueryEscape(query), perPage, page,
	)

	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "github-search-demo")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api error %d: %s", resp.StatusCode, string(body))
	}

	var result searchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	repos := make([]Repository, 0, len(result.Items))
	for _, item := range result.Items {
		desc := ""
		if item.Description != nil {
			desc = *item.Description
		}
		lang := ""
		if item.Language != nil {
			lang = *item.Language
		}
		repos = append(repos, Repository{
			ID:          item.ID,
			Name:        item.Name,
			FullName:    item.FullName,
			Description: desc,
			Language:    lang,
			Stars:       item.Stars,
			Forks:       item.Forks,
			Topics:      item.Topics,
			HTMLURL:     item.HTMLURL,
			Owner:       item.Owner.Login,
			CreatedAt:   item.CreatedAt,
		})
	}
	return repos, nil
}
