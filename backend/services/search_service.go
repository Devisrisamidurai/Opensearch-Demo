package services

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/devis/github-search-demo/backend/opensearch"
)

type SearchService struct {
	os *opensearch.Client
}

func NewSearchService(osClient *opensearch.Client) *SearchService {
	return &SearchService{os: osClient}
}

type RepositoryResult struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Stars       int      `json:"stars"`
	Language    string   `json:"language"`
	HTMLURL     string   `json:"html_url"`
	Topics      []string `json:"topics"`
	Score       float64  `json:"score"`
	Owner       string   `json:"owner"`
}

type SearchResponse struct {
	Total   int                `json:"total"`
	Results []RepositoryResult `json:"results"`
	Query   string             `json:"query"`
}

type SuggestResponse struct {
	Suggestions []string `json:"suggestions"`
}

type AnalyticsResponse struct {
	TopLanguages       map[string]int        `json:"top_languages"`
	TopTopics          map[string]int        `json:"top_topics"`
	MostStarred        []RepositoryResult    `json:"most_starred"`
	RepositoryCount    int                   `json:"repository_count"`
}

type ExplainResponse struct {
	Score       float64 `json:"score"`
	Explanation any     `json:"explanation"`
	Matched     bool    `json:"matched"`
}

func (s *SearchService) buildFilters(language string, minStars int) []map[string]any {
	filters := make([]map[string]any, 0)
	if language != "" {
		filters = append(filters, map[string]any{
			"term": map[string]any{"language": language},
		})
	}
	if minStars > 0 {
		filters = append(filters, map[string]any{
			"range": map[string]any{"stars": map[string]any{"gte": minStars}},
		})
	}
	return filters
}

func (s *SearchService) Search(query, language string, minStars int) (*SearchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return &SearchResponse{Total: 0, Results: []RepositoryResult{}, Query: query}, nil
	}

	boolQuery := map[string]any{
		"must": []map[string]any{
			{
				"multi_match": map[string]any{
					"query":  query,
					"fields": []string{"name^3", "description", "topics^2"},
					"type":   "best_fields",
				},
			},
		},
	}

	if filters := s.buildFilters(language, minStars); len(filters) > 0 {
		boolQuery["filter"] = filters
	}

	body := map[string]any{
		"size": 20,
		"query": map[string]any{
			"bool": boolQuery,
		},
		"highlight": map[string]any{
			"fields": map[string]any{
				"name":        map[string]any{},
				"description": map[string]any{},
				"topics":      map[string]any{},
			},
		},
	}

	data, err := s.os.Search(body)
	if err != nil {
		return nil, err
	}
	return parseSearchResults(data, query)
}

func (s *SearchService) SemanticSearch(query string, language string, minStars int) (*SearchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return &SearchResponse{Total: 0, Results: []RepositoryResult{}, Query: query}, nil
	}

	embedding, err := s.getEmbedding(query)
	if err != nil {
		return nil, fmt.Errorf("embedding failed: %w", err)
	}

	knnQuery := map[string]any{
		"knn": map[string]any{
			"embedding": map[string]any{
				"vector": embedding,
				"k":      20,
			},
		},
	}

	var finalQuery map[string]any
	filters := s.buildFilters(language, minStars)
	if len(filters) > 0 {
		finalQuery = map[string]any{
			"bool": map[string]any{
				"must":   []map[string]any{knnQuery},
				"filter": filters,
			},
		}
	} else {
		finalQuery = knnQuery
	}

	body := map[string]any{
		"size":  20,
		"query": finalQuery,
	}

	data, err := s.os.Search(body)
	if err != nil {
		return nil, err
	}
	return parseSearchResults(data, query)
}

func (s *SearchService) getEmbedding(text string) ([]float64, error) {
	embedURL := os.Getenv("EMBEDDING_URL")
	if embedURL == "" {
		embedURL = "http://localhost:8001/embed"
	}

	body := map[string]any{"text": text}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	resp, err := s.os.HTTPPost(embedURL, data)
	if err != nil {
		return nil, err
	}

	var result struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Embedding, nil
}

func (s *SearchService) Suggest(prefix string) (*SuggestResponse, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return &SuggestResponse{Suggestions: []string{}}, nil
	}

	body := map[string]any{
		"suggest": map[string]any{
			"repo-suggest": map[string]any{
				"prefix": prefix,
				"completion": map[string]any{
					"field": "autocomplete",
					"size":  10,
					"skip_duplicates": true,
				},
			},
		},
	}

	data, err := s.os.Search(body)
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Suggest map[string][]struct {
			Options []struct {
				Text string `json:"text"`
			} `json:"options"`
		} `json:"suggest"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	suggestions := make([]string, 0, 10)
	for _, entry := range parsed.Suggest["repo-suggest"] {
		for _, opt := range entry.Options {
			suggestions = append(suggestions, opt.Text)
		}
	}
	return &SuggestResponse{Suggestions: suggestions}, nil
}

func (s *SearchService) Analytics() (*AnalyticsResponse, error) {
	body := map[string]any{
		"size": 0,
		"aggs": map[string]any{
			"top_languages": map[string]any{
				"terms": map[string]any{
					"field": "language",
					"size":  10,
				},
			},
			"top_topics": map[string]any{
				"terms": map[string]any{
					"field": "topics",
					"size":  15,
				},
			},
			"most_starred": map[string]any{
				"top_hits": map[string]any{
					"size": 5,
					"sort": []map[string]any{
						{"stars": map[string]any{"order": "desc"}},
					},
					"_source": []string{"id", "name", "description", "stars", "language", "html_url", "topics", "owner"},
				},
			},
		},
	}

	data, err := s.os.Search(body)
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Hits struct {
			Total struct {
				Value int `json:"value"`
			} `json:"total"`
		} `json:"hits"`
		Aggregations struct {
			TopLanguages struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int    `json:"doc_count"`
				} `json:"buckets"`
			} `json:"top_languages"`
			TopTopics struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int    `json:"doc_count"`
				} `json:"buckets"`
			} `json:"top_topics"`
			MostStarred struct {
				Hits struct {
					Hits []struct {
						Source RepositoryResult `json:"_source"`
					} `json:"hits"`
				} `json:"hits"`
			} `json:"most_starred"`
		} `json:"aggregations"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	langs := make(map[string]int)
	for _, b := range parsed.Aggregations.TopLanguages.Buckets {
		langs[b.Key] = b.DocCount
	}
	topics := make(map[string]int)
	for _, b := range parsed.Aggregations.TopTopics.Buckets {
		topics[b.Key] = b.DocCount
	}

	mostStarred := make([]RepositoryResult, 0)
	for _, hit := range parsed.Aggregations.MostStarred.Hits.Hits {
		mostStarred = append(mostStarred, hit.Source)
	}

	return &AnalyticsResponse{
		TopLanguages:    langs,
		TopTopics:       topics,
		MostStarred:     mostStarred,
		RepositoryCount: parsed.Hits.Total.Value,
	}, nil
}

func (s *SearchService) Explain(docID, query string) (*ExplainResponse, error) {
	body := map[string]any{
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":  query,
				"fields": []string{"name^3", "description", "topics^2"},
			},
		},
	}

	data, err := s.os.Explain(docID, body)
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Matched     bool    `json:"matched"`
		Explanation any     `json:"explanation"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	score := extractScore(parsed.Explanation)
	return &ExplainResponse{
		Score:       score,
		Explanation: parsed.Explanation,
		Matched:     parsed.Matched,
	}, nil
}

func parseSearchResults(data []byte, query string) (*SearchResponse, error) {
	var parsed struct {
		Hits struct {
			Total struct {
				Value int `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID     string           `json:"_id"`
				Score  float64          `json:"_score"`
				Source RepositoryResult `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	results := make([]RepositoryResult, 0, len(parsed.Hits.Hits))
	for _, hit := range parsed.Hits.Hits {
		r := hit.Source
		r.ID = hit.ID
		r.Score = hit.Score
		results = append(results, r)
	}

	return &SearchResponse{
		Total:   parsed.Hits.Total.Value,
		Results: results,
		Query:   query,
	}, nil
}

func extractScore(explanation any) float64 {
	if explanation == nil {
		return 0
	}
	m, ok := explanation.(map[string]any)
	if !ok {
		return 0
	}
	if v, ok := m["value"].(float64); ok {
		return v
	}
	return 0
}
