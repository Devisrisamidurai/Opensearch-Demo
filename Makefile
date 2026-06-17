.PHONY: up down ingest api frontend embed dev

up:
	docker compose up -d

down:
	docker compose down

embed:
	cd embedding-service && uvicorn app:app --host 0.0.0.0 --port 8001

ingest:
	cd scripts && go run ingest.go

api:
	cd backend && go run main.go

frontend:
	cd frontend && npm run dev

dev:
	@echo "Run each service in a separate terminal:"
	@echo "  make up"
	@echo "  make embed"
	@echo "  make ingest"
	@echo "  make api"
	@echo "  make frontend"
