package opensearch

import "net/http"

func (c *Client) EnsureIndex() error {
	_, status, err := c.do(http.MethodHead, "/"+IndexName, nil)
	if err != nil && status != 404 {
		return err
	}
	if status == 200 {
		return nil
	}

	mapping := map[string]any{
		"settings": map[string]any{
			"index": map[string]any{
				"knn": true,
				"number_of_shards":   1,
				"number_of_replicas": 0,
				"similarity": map[string]any{
					"default": map[string]any{
						"type": "BM25",
					},
				},
			},
		},
		"mappings": map[string]any{
			"properties": map[string]any{
				"id":          map[string]any{"type": "keyword"},
				"name":        map[string]any{"type": "text"},
				"full_name":   map[string]any{"type": "keyword"},
				"description": map[string]any{"type": "text"},
				"language":    map[string]any{"type": "keyword"},
				"stars":       map[string]any{"type": "integer"},
				"forks":       map[string]any{"type": "integer"},
				"topics":      map[string]any{"type": "keyword"},
				"html_url":    map[string]any{"type": "keyword"},
				"owner":       map[string]any{"type": "keyword"},
				"created_at":  map[string]any{"type": "date"},
				"autocomplete": map[string]any{
					"type": "completion",
				},
				"embedding": map[string]any{
					"type":      "knn_vector",
					"dimension": 384,
					"method": map[string]any{
						"name":       "hnsw",
						"space_type": "cosinesimil",
						"engine":     "nmslib",
					},
				},
			},
		},
	}

	_, _, err = c.do(http.MethodPut, "/"+IndexName, mapping)
	return err
}
