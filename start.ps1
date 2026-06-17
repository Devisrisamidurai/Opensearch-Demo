@echo off
echo GitHub Repository Search Engine - Setup Helper
echo.
echo 1. Start OpenSearch:     docker compose up -d
echo 2. Start Embeddings:     cd embedding-service ^&^& uvicorn app:app --port 8001
echo 3. Ingest data:          cd scripts ^&^& go run ingest.go
echo 4. Start API:            cd backend ^&^& go run main.go
echo 5. Start Frontend:       cd frontend ^&^& npm run dev
echo.
echo Open http://localhost:5173 when all services are running.
