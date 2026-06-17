package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/devis/github-search-demo/backend/github"
	"github.com/devis/github-search-demo/backend/opensearch"
)

var searchQueries = []string{
	"golang",
	"kubernetes",
	"microservices",
	"opensearch",
	"docker",
	"react",
}

type repoDocument struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	Language    string    `json:"language"`
	Stars       int       `json:"stars"`
	Forks       int       `json:"forks"`
	Topics      []string  `json:"topics"`
	HTMLURL     string    `json:"html_url"`
	Owner       string    `json:"owner"`
	CreatedAt   string    `json:"created_at"`
	Autocomplete struct {
		Input []string `json:"input"`
	} `json:"autocomplete"`
	Embedding []float64 `json:"embedding,omitempty"`
}

func main() {
	osURL := envOr("OPENSEARCH_URL", "http://localhost:9200")
	embedURL := envOr("EMBEDDING_URL", "http://localhost:8001/embed")

	waitForOpenSearch(osURL)

	osClient := opensearch.NewClient()
	if err := osClient.DeleteIndex(); err != nil {
		log.Fatalf("failed to delete index: %v", err)
	}
	if err := osClient.EnsureIndex(); err != nil {
		log.Fatalf("failed to create index: %v", err)
	}

	ghClient := github.NewClient()
	seen := make(map[int64]bool)
	docs := make([]repoDocument, 0)

	for _, query := range searchQueries {
		log.Printf("Fetching repositories for query: %s", query)
		for page := 1; page <= 3; page++ {
			repos, err := ghClient.SearchRepositories(query, 30, page)
			if err != nil {
				log.Printf("warning: github search failed for %s page %d: %v", query, page, err)
				time.Sleep(2 * time.Second)
				continue
			}
			for _, repo := range repos {
				if seen[repo.ID] {
					continue
				}
				seen[repo.ID] = true
				docs = append(docs, toDocument(repo))
			}
			time.Sleep(1 * time.Second)
		}
	}

	log.Printf("Indexing %d unique repositories...", len(docs))
	indexed := 0
	for i, doc := range docs {
		embedding, err := fetchEmbedding(embedURL, buildEmbedText(doc))
		if err != nil {
			log.Printf("warning: embedding failed for %s: %v", doc.FullName, err)
		} else {
			doc.Embedding = embedding
		}

		if err := indexDocument(osURL, doc); err != nil {
			log.Printf("warning: index failed for %s: %v", doc.FullName, err)
			continue
		}
		indexed++
		if (i+1)%10 == 0 {
			log.Printf("Indexed %d/%d repositories", indexed, len(docs))
		}
	}

	log.Printf("Done! Indexed %d repositories into %s", indexed, opensearch.IndexName)
}

func waitForOpenSearch(url string) {
	client := &http.Client{Timeout: 5 * time.Second}
	for i := 0; i < 30; i++ {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				log.Println("OpenSearch is ready")
				return
			}
		}
		log.Println("Waiting for OpenSearch...")
		time.Sleep(2 * time.Second)
	}
	log.Fatal("OpenSearch did not become ready in time")
}

func toDocument(repo github.Repository) repoDocument {
	inputs := []string{repo.Name, repo.FullName}
	for _, topic := range repo.Topics {
		inputs = append(inputs, topic)
	}

	doc := repoDocument{
		ID:          strconv.FormatInt(repo.ID, 10),
		Name:        repo.Name,
		FullName:    repo.FullName,
		Description: repo.Description,
		Language:    repo.Language,
		Stars:       repo.Stars,
		Forks:       repo.Forks,
		Topics:      repo.Topics,
		HTMLURL:     repo.HTMLURL,
		Owner:       repo.Owner,
		CreatedAt:   repo.CreatedAt,
	}
	doc.Autocomplete.Input = inputs
	return doc
}

func buildEmbedText(doc repoDocument) string {
	parts := []string{doc.Name, doc.FullName, doc.Description}
	parts = append(parts, doc.Topics...)
	return strings.Join(parts, " ")
}

func fetchEmbedding(url, text string) ([]float64, error) {
	body, _ := json.Marshal(map[string]string{"text": text})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("embedding service error: %s", string(data))
	}

	var result struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result.Embedding, nil
}

func indexDocument(osURL string, doc repoDocument) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/%s/_doc/%s", osURL, opensearch.IndexName, doc.ID)
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("index error %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
