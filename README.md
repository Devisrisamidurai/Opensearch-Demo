# GitHub Repository Search Engine

A portfolio demo showcasing [OpenSearch](https://opensearch.org/) capabilities: full-text BM25 search, filters, autocomplete, aggregations, score explanation, and semantic vector search — all backed by real GitHub repository data.

## Architecture

```mermaid
flowchart TB
    subgraph Client
        UI[React + Vite Dashboard]
    end

    subgraph Backend
        API[Go REST API :8080]
    end

    subgraph Data Pipeline
        Ingest[ingest.go]
        GH[GitHub REST API]
        Embed[Embedding Service :8001]
    end

    subgraph Storage
        OS[(OpenSearch :9200)]
        OSD[OpenSearch Dashboards :5601]
    end

    UI -->|/search /suggest /analytics| API
    API --> OS
    Ingest --> GH
    Ingest --> Embed
    Ingest -->|index docs| OS
    API -->|semantic query| Embed
    OSD --> OS
```

### Components

| Component | Role |
|-----------|------|
| **OpenSearch** | Search index (`github_repositories`) with BM25 text fields + kNN vectors |
| **Go API** | Search, filters, autocomplete, analytics, explain endpoints |
| **ingest.go** | Fetches repos from GitHub API and indexes into OpenSearch |
| **Embedding Service** | `sentence-transformers/all-MiniLM-L6-v2` for semantic search |
| **React UI** | Dashboard with search, filters, charts, and side-by-side comparison |

## Features

- **Repository ingestion** — Indexes repos for: `golang`, `kubernetes`, `microservices`, `opensearch`, `docker`, `react`
- **BM25 full-text search** — `multi_match` across `name`, `description`, `topics`
- **Filters** — `language` and `minStars` query params
- **Autocomplete** — OpenSearch completion suggester on repo names/topics
- **Aggregations** — Top languages, topics, most starred repos, total count
- **Explain Score** — OpenSearch `_explain` API per result
- **Semantic search (bonus)** — kNN vector search vs BM25 side-by-side

## Prerequisites

- Docker Desktop (4 GB+ RAM recommended)
- Go 1.22+
- Node.js 18+
- Python 3.10+ (for embedding service)
- Optional: `GITHUB_TOKEN` for higher GitHub API rate limits

## Quick Start

### 1. Start OpenSearch

```bash
docker compose up -d
```

Wait until OpenSearch is healthy:

```bash
curl http://localhost:9200
```

### 2. Start Embedding Service

```bash
cd embedding-service
pip install -r requirements.txt
uvicorn app:app --host 0.0.0.0 --port 8001
```

First run downloads the `all-MiniLM-L6-v2` model (~90 MB).

### 3. Ingest GitHub Data

```bash
# Optional: export GITHUB_TOKEN=ghp_xxx
cd scripts
go run ingest.go
```

This creates the `github_repositories` index, fetches ~500 unique repos, generates embeddings, and indexes them.

### 4. Start Backend API

```bash
cd backend
go mod tidy
go run main.go
```

API runs at `http://localhost:8080`.

### 5. Start Frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`.

## API Endpoints

| Endpoint | Description | Example |
|----------|-------------|---------|
| `GET /search` | BM25 keyword search | `/search?q=golang&language=Go&minStars=500` |
| `GET /search/semantic` | kNN semantic search | `/search/semantic?q=authentication%20service` |
| `GET /suggest` | Autocomplete | `/suggest?q=gol` |
| `GET /analytics` | Aggregations | `/analytics` |
| `GET /explain` | Score explanation | `/explain?id=123&q=golang` |
| `GET /health` | Health check | `/health` |

## Index Mapping

```json
{
  "name":        { "type": "text" },
  "description": { "type": "text" },
  "language":    { "type": "keyword" },
  "stars":       { "type": "integer" },
  "topics":      { "type": "keyword" },
  "owner":       { "type": "keyword" },
  "autocomplete":{ "type": "completion" },
  "embedding":   { "type": "knn_vector", "dimension": 384 }
}
```

BM25 is configured as the default similarity algorithm.

## How OpenSearch Ranking Works

1. **Query parsing** — Your search string is analyzed into terms.
2. **multi_match** — Terms are matched against `name` (boost ×3), `topics` (×2), and `description`.
3. **BM25 scoring** — Each field contributes a BM25 score based on term frequency and inverse document frequency.
4. **Filtering** — Language and minimum stars are applied as filter clauses (no score impact).
5. **Explain API** — Click "Explain Score" to see the full scoring tree: which terms matched, field weights, and combined BM25 value.

**Semantic search** uses a different path: your query is embedded into a 384-dimension vector, then OpenSearch kNN finds the nearest repo vectors by cosine similarity — surfacing conceptually similar repos even without exact keyword matches.

## Demo Queries

Try these from the UI chips:

- `golang authentication`
- `docker monitoring`
- `react dashboard`
- `kubernetes operator`
- `opensearch vector search`

Toggle **Compare BM25 vs Semantic** to see keyword vs meaning-based results side-by-side.

## Screenshots

> Run the app locally, then capture screenshots of:
> 1. Main search dashboard with results
> 2. Side-by-side BM25 vs Semantic comparison
> 3. Analytics sidebar with language/topic charts
> 4. Explain Score panel expanded on a result

Place images in `docs/screenshots/` for your portfolio.

## Project Structure

```
github-search-demo/
├── backend/
│   ├── handlers/       # HTTP handlers
│   ├── services/       # Search business logic
│   ├── opensearch/     # OpenSearch client & mapping
│   ├── github/         # GitHub API client
│   └── main.go
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── api.js
│   │   └── App.jsx
│   └── package.json
├── scripts/
│   └── ingest.go       # Data ingestion script
├── embedding-service/
│   ├── app.py          # Sentence-transformer API
│   └── requirements.txt
├── docker-compose.yml
└── README.md
```

## Troubleshooting

### OpenSearch won't start

- Ensure Docker has at least 4 GB RAM allocated.
- On Linux, run: `sudo sysctl -w vm.max_map_count=262144`
- Check logs: `docker compose logs opensearch`

### `connection refused` on port 9200

OpenSearch may still be starting. Wait 30–60 seconds and retry `curl http://localhost:9200`.

### GitHub API rate limit (403)

Set a personal access token:

```bash
export GITHUB_TOKEN=ghp_your_token_here
```

### Semantic search fails

Ensure the embedding service is running on port 8001:

```bash
curl -X POST http://localhost:8001/embed -H "Content-Type: application/json" -d "{\"text\":\"hello\"}"
```

### No search results

Run the ingestion script first. Verify documents exist:

```bash
curl http://localhost:9200/github_repositories/_count
```

### Index already exists with wrong mapping

Re-run ingestion (it deletes and recreates the index):

```bash
cd scripts && go run ingest.go
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENSEARCH_URL` | `http://localhost:9200` | OpenSearch endpoint |
| `EMBEDDING_URL` | `http://localhost:8001/embed` | Embedding service URL |
| `GITHUB_TOKEN` | — | GitHub API token (recommended) |
| `PORT` | `8080` | Backend API port |

## License

MIT — Demo/portfolio use.
