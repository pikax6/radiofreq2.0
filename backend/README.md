# backend

## Stack
- Go 1.22
- Gin
- MongoDB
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

## Seed data
On startup (`SEED_ON_START=true`) backend imports CSV files under `data/` into MongoDB collections:
- users
- versions
- regions
- footnotes
- allocations
- documents

Search history collection is not reset by seeding.
