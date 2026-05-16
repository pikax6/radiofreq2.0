# backend

## Stack
- Go 1.22
- Gin
- MongoDB
- MinIO/S3 for document files
- JWT auth

## Run with Docker Compose
From repository root:

```bash
docker compose up --build
```

Backend API base URL:
- `http://localhost:8080`

MongoDB:
- `mongodb://localhost:27017`

## Environment variables
- `APP_PORT` default `8080`
- `MONGO_URI` default `mongodb://localhost:27017`
- `MONGO_DB` default `radiofreq`
- `JWT_SECRET` default `change-me`
- `JWT_EXPIRE_HOURS` default `24`
- `PUBLIC_BASE_URL` default `http://localhost:8080`
- `CSV_DIR` default `./data`
- `SEED_ON_START` default `true`
- `TEMP_URL_TTL_MINUTES` default `15`
- `CORS_ALLOW_ORIGIN` default `http://localhost:5173`
- `S3_ENDPOINT` default `localhost:9000`
- `S3_ACCESS_KEY` default `radiofreq`
- `S3_SECRET_KEY` default `radiofreq-secret`
- `S3_BUCKET` default `radiofreq-documents`
- `S3_REGION` default `us-east-1`
- `S3_USE_SSL` default `false`
- `MARKITDOWN_COMMAND` default `markitdown`

## Document module
- Uploaded PDF/Word files are stored only in S3-compatible object storage.
- MongoDB stores document metadata, extracted searchable `content`, and the S3 `storageKey`.
- Full-text searchable `content` is extracted by the `markitdown` CLI during upload.
- Preview/download URLs are temporary signed backend URLs that stream files from S3.

## Seed data
On startup (`SEED_ON_START=true`) backend imports CSV files under `data/` into MongoDB collections:
- users
- versions
- regions
- footnotes
- allocations
- documents (metadata only; seed data is empty by default)

Search history collection is reset by seeding.
