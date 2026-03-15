# Deploying Reddy to GCP Cloud Run

This document describes how to build, push, and deploy the Reddy app on
Google Cloud Platform using Cloud Run.

## Prerequisites

- [Google Cloud SDK](https://cloud.google.com/sdk) (`gcloud`) installed and authenticated
- Docker installed locally (or use Cloud Build)
- A GCP project with billing enabled
- Cloud Run API enabled: `gcloud services enable run.googleapis.com`
- Artifact Registry API enabled: `gcloud services enable artifactregistry.googleapis.com`

---

## 1. Set environment variables

```bash
export PROJECT_ID=your-gcp-project-id
export REGION=us-west1          # closest to Palo Alto
export REPO=reddy-repo
export IMAGE=${REGION}-docker.pkg.dev/${PROJECT_ID}/${REPO}/reddy
```

---

## 2. Create an Artifact Registry repository

```bash
gcloud artifacts repositories create ${REPO} \
  --repository-format=docker \
  --location=${REGION} \
  --description="Reddy app images"
```

---

## 3. Build and push the Docker image

### Option A — Local Docker build

```bash
# Authenticate Docker to Artifact Registry
gcloud auth configure-docker ${REGION}-docker.pkg.dev

# Build and push
docker build -t ${IMAGE}:latest .
docker push ${IMAGE}:latest
```

### Option B — Cloud Build (no local Docker required)

```bash
gcloud builds submit --tag ${IMAGE}:latest .
```

---

## 4. Deploy to Cloud Run

```bash
gcloud run deploy reddy \
  --image=${IMAGE}:latest \
  --region=${REGION} \
  --platform=managed \
  --allow-unauthenticated \
  --port=8080 \
  --memory=512Mi \
  --cpu=1 \
  --set-env-vars="PORT=8080"
```

The command prints the service URL when complete, e.g.:
`https://reddy-xxxx-uw.a.run.app`

---

## 5. Persistent database with Cloud Storage (optional but recommended)

Cloud Run containers are ephemeral — the SQLite file is lost on restart.
Mount a Cloud Storage FUSE bucket as a volume to persist the database:

```bash
# Create a GCS bucket
gsutil mb -l ${REGION} gs://${PROJECT_ID}-reddy-data

# Redeploy with the volume mount
gcloud run deploy reddy \
  --image=${IMAGE}:latest \
  --region=${REGION} \
  --platform=managed \
  --allow-unauthenticated \
  --memory=512Mi \
  --add-volume=name=data,type=cloud-storage,bucket=${PROJECT_ID}-reddy-data \
  --add-volume-mount=volume=data,mount-path=/data \
  --set-env-vars="PORT=8080" \
  --args="-db,/data/activities.db,-static,/app/frontend/dist/reddy-frontend"
```

---

## 6. Schedule activity collection with Cloud Scheduler

The collector is a separate binary that needs to run periodically.
Use Cloud Run Jobs + Cloud Scheduler:

```bash
# Create a Cloud Run Job for the collector
gcloud run jobs create reddy-collector \
  --image=${IMAGE}:latest \
  --region=${REGION} \
  --memory=512Mi \
  --set-env-vars="PORT=8080" \
  --args="-db,/data/activities.db" \
  --add-volume=name=data,type=cloud-storage,bucket=${PROJECT_ID}-reddy-data \
  --add-volume-mount=volume=data,mount-path=/data \
  --entrypoint="/app/collector"

# Schedule it to run daily at 8am PT
gcloud scheduler jobs create http reddy-collect-daily \
  --location=${REGION} \
  --schedule="0 8 * * *" \
  --time-zone="America/Los_Angeles" \
  --uri="https://${REGION}-run.googleapis.com/apis/run.googleapis.com/v1/namespaces/${PROJECT_ID}/jobs/reddy-collector:run" \
  --http-method=POST \
  --oauth-service-account-email=$(gcloud iam service-accounts list --filter="displayName:Default" --format="value(email)" | head -1)
```

> **Note:** The collector image needs a collector binary. Add this to the
> Dockerfile after the Go build stage:
> ```
> COPY --from=backend-build /app/backend/collector /app/collector
> ```
> And update the Go build step to also build the collector:
> ```
> RUN go build -o /server ./cmd/server && go build -o /collector ./cmd/collector
> ```

---

## 7. RedNote MCP authentication

The collector spawns `rednote-mcp --stdio` as a subprocess. You must
first authenticate by running the init command **once** on a machine with
a browser:

```bash
npm install -g rednote-mcp
rednote-mcp init   # opens browser for Xiaohongshu login
```

This writes cookies to `~/.mcp/rednote/cookies.json`.

For Cloud Run, you have two options:

**Option A — Include cookies in the image (simple, but cookies expire)**
```dockerfile
COPY rednote-cookies.json /root/.mcp/rednote/cookies.json
```

**Option B — Store cookies in Secret Manager (recommended)**
```bash
# Store the cookie file as a secret
gcloud secrets create rednote-cookies \
  --data-file=$HOME/.mcp/rednote/cookies.json

# Mount secret as a file at deploy time
gcloud run deploy reddy \
  --set-secrets=/root/.mcp/rednote/cookies.json=rednote-cookies:latest \
  ...
```

---

## Local development

```bash
# Terminal 1: Go API server
make dev-backend

# Terminal 2: Angular dev server (proxies /api to :8080)
make dev-frontend

# Run collector manually
make collect
```

## Full local build

```bash
make build-frontend   # ng build --configuration=production
make build-backend    # go build ./...
make docker-build     # docker build -t reddy:latest .
```
