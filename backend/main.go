package main

import (
	"log"
	"net/http"
	"os"

	"github.com/devis/github-search-demo/backend/handlers"
	"github.com/devis/github-search-demo/backend/opensearch"
	"github.com/devis/github-search-demo/backend/services"
	"github.com/gorilla/mux"
)

func main() {
	osClient := opensearch.NewClient()
	if err := osClient.Ping(); err != nil {
		log.Printf("warning: opensearch not reachable yet: %v", err)
	}
	if err := osClient.EnsureIndex(); err != nil {
		log.Printf("warning: could not ensure index: %v", err)
	}

	searchService := services.NewSearchService(osClient)
	h := handlers.NewHandler(searchService)

	r := mux.NewRouter()
	r.HandleFunc("/health", h.Health).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/search", h.Search).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/search/semantic", h.SemanticSearch).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/suggest", h.Suggest).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/analytics", h.Analytics).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/explain", h.Explain).Methods(http.MethodGet, http.MethodOptions)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("GitHub Repository Search API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
