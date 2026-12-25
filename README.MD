# CVWO Forum App

A web forum built with React, TypeScript, Go, and PostgreSQL.

## Project structure

- `frontend/`: React + TypeScript frontend using Vite
- `backend/`: Go backend API

## Run locally

### Frontend

```bash
cd frontend
npm install
npm run dev
```

### Backend

Open a separate terminal:

```bash
cd backend
go run ./cmd/api
```

Frontend: http://localhost:5173

Backend health endpoint: http://localhost:8080/api/health

### FRONTEND setup
1. npm create vite@latest frontend -- --template react-ts
2. cd frontend
3. npm install
4. npm run dev
serving at http://localhost:5173.

### BACKEND setup
1. brew install go
2. mkdir -p backend/cmd/api
3. cd backend
4. go mod init github.com/YOUR_GITHUB_USERNAME/CVWO-Forum-App/backend
5. go fmt ./...
   go run ./cmd/api
6. http://localhost:8080/api/health

CVWO-Forum-App/
├── frontend/
└── backend/
    ├── cmd/
    │   └── api/
    │       └── main.go
    └── go.mod

### Setting up Supabase PostgreSQL DB

create project in supabase, copy down session pooler connection string

install go package: 
go get github.com/jackc/pgx/v5/pgxpool@latest
go get github.com/joho/godotenv@latest

Create Backend/.env to store:
DATABASE_URL="URL"

API to test if database is connected successfully.
http://localhost:8080/api/health/db

Since we are using Supabase DB, there isnt a need to do migration or have db model, simply run the DB SQL script in supabase to directly create the entire Database schema.

## JWT token setup
go get github.com/golang-jwt/jwt/v5@latest
openssl rand -hex 32 //generate signing secret
JWT_SECRET_HEX="paste_the_generated_value_here"
COOKIE_SECURE=false
TRUSTED_ORIGINS=http://localhost:5173