# Video Encoder

Go service for video encoding workflows. Uses PostgreSQL in development, SQLite in tests, FFmpeg, and Bento4 (DASH packaging).

## Stack

- Go 1.21+
- GORM (PostgreSQL / SQLite)
- Docker (dev environment with FFmpeg + Bento4)
- Logrus


## Prerequisites

- Docker & Docker Compose
- PostgreSQL (for local/dev when not using in-memory tests)

## Setup

1. Clone the repo.

2. Copy environment variables (create `.env` at repo root):

   ```env
   DB_TYPE=postgres
   DSN=dbname=encoder sslmode=disable user={YOUR_USER} password={YOUR_PASSWORD} host=localhost

   DB_TYPE_TEST=sqlite3
   DSN_TEST=:memory:

   ENV=dev
   DEBUG=true
   AUTO_MIGRATE_DB=true
