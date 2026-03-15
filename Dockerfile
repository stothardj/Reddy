# Multi-stage Dockerfile for the Reddy activities app.
# Stage 1: Build Angular frontend
# Stage 2: Build Go backend
# Stage 3: Minimal runtime image

# ── Stage 1: Angular build ──────────────────────────────────────────────────
FROM node:20-alpine AS frontend-build

WORKDIR /app/frontend
COPY reddy-frontend/package*.json ./
RUN npm ci --quiet

COPY reddy-frontend/ .
RUN npx ng build --configuration=production


# ── Stage 2: Go build ────────────────────────────────────────────────────────
FROM golang:1.25-alpine AS backend-build

WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
# Copy compiled Angular assets so they can be embedded or served at runtime.
COPY --from=frontend-build /app/frontend/dist/reddy-frontend ./frontend-dist

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /collector ./cmd/collector


# ── Stage 3: Runtime ─────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12

WORKDIR /app

COPY --from=backend-build /server /app/server
COPY --from=backend-build /collector /app/collector
COPY --from=frontend-build /app/frontend/dist/reddy-frontend /app/frontend/dist/reddy-frontend

# Cloud Run injects PORT; default to 8080.
ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/app/server", \
  "-static", "/app/frontend/dist/reddy-frontend"]
