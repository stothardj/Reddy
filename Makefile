# Makefile for Reddy — toddler activities app
.PHONY: dev-backend dev-frontend build collect test docker-build

BACKEND_DIR  := backend
FRONTEND_DIR := reddy-frontend
DB_PATH      := ./activities.db

## Run the Go API server locally (requires a built frontend or ng serve)
dev-backend:
	cd $(BACKEND_DIR) && go run ./cmd/server -db $(DB_PATH)

## Run the Angular dev server with API proxy to localhost:8080
dev-frontend:
	cd $(FRONTEND_DIR) && ng serve

## Build the Angular frontend
build-frontend:
	cd $(FRONTEND_DIR) && ng build --configuration=production

## Build the Go backend binaries
build-backend:
	cd $(BACKEND_DIR) && go build ./...

## Run the MCP collector once to populate the database
collect:
	cd $(BACKEND_DIR) && go run ./cmd/collector -db $(DB_PATH)

## Build the production Docker image
docker-build:
	docker build -t reddy:latest .

## Run the Docker image locally
docker-run:
	docker run --rm -p 8080:8080 -v $(PWD)/data:/app/data reddy:latest \
	  -db /app/data/activities.db
