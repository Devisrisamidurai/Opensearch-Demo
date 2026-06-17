package opensearch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const IndexName = "github_repositories"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	baseURL := os.Getenv("OPENSEARCH_URL")
	if baseURL == "" {
		baseURL = "http://localhost:9200"
	}
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) do(method, path string, body any) ([]byte, int, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode >= 400 {
		return data, resp.StatusCode, fmt.Errorf("opensearch %s %s: %s", method, path, string(data))
	}
	return data, resp.StatusCode, nil
}

func (c *Client) Search(body map[string]any) ([]byte, error) {
	data, _, err := c.do(http.MethodPost, "/"+IndexName+"/_search", body)
	return data, err
}

func (c *Client) Explain(docID string, body map[string]any) ([]byte, error) {
	data, _, err := c.do(http.MethodPost, fmt.Sprintf("/%s/_explain/%s", IndexName, docID), body)
	return data, err
}

func (c *Client) Ping() error {
	_, _, err := c.do(http.MethodGet, "/", nil)
	return err
}

func (c *Client) Do(method, path string, body any) ([]byte, int, error) {
	return c.do(method, path, body)
}

func (c *Client) DeleteIndex() error {
	_, status, err := c.do(http.MethodDelete, "/"+IndexName, nil)
	if err != nil && status != 404 {
		return err
	}
	return nil
}

func (c *Client) HTTPPost(url string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("http post %s: %s", url, string(data))
	}
	return data, nil
}
