# InsightQL – Natural Language to SQL Analytics Dashboard

InsightQL is an AI-powered Business Intelligence (BI) platform that converts plain-English business questions into **validated, read-only PostgreSQL queries**, executes them safely, and renders interactive tables and charts.

## Tech Stack
- **Frontend:** SolidJS, TypeScript, Tailwind CSS, Chart.js, Axios
- **Backend:** Go (Golang), `pgx/v5`, pure-Go SQL AST validation
- **Database:** PostgreSQL (`insightql_demo`)
- **AI:** Gemini / OpenAI Function Calling (Tool Calling)

---

## Prerequisites
- **Go** 1.22+ (`go version`)
- **Node.js** 18+ (`node --version`)
- **PostgreSQL** 15+ (local installation or Docker)

---

## Quick Start (Phase 1: Database & Go Backend)

### 1. Start PostgreSQL & Create `insightql_demo`
If you have Docker installed, you can start a local PostgreSQL instance with:
```powershell
docker run --name insightql-pg -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=insightql_demo -p 5432:5432 -d postgres:16
```
Or create the database in your local PostgreSQL installation:
```sql
CREATE DATABASE insightql_demo;
```

### 2. Load Schema & Synthetic Data (1,200+ records)
Using `psql` (or via Docker `docker exec -i insightql-pg psql -U postgres -d insightql_demo`):
```powershell
psql -U postgres -d insightql_demo -f database/schema.sql
psql -U postgres -d insightql_demo -f database/seed.sql
```

### 3. Configure Environment Variables
Copy `backend/.env.example` to `backend/.env` and update your PostgreSQL credentials if needed:
```powershell
Copy-Item backend/.env.example backend/.env
```

### 4. Run the Go Backend
```powershell
cd backend
go mod tidy
go run ./cmd/server
```

### 5. Verify Phase 1 Endpoints
- **Health Check:** `GET http://localhost:8080/health`
- **Database Schema:** `GET http://localhost:8080/api/schema`
- **Table Relationships:** `GET http://localhost:8080/api/schema/relationships`

---

## Project Structure
```text
insightQL/
├── backend/
│   ├── cmd/server/main.go
│   └── internal/
│       ├── config/
│       ├── database/
│       ├── services/        (Phase 2+)
│       ├── ai/              (Phase 3+)
│       ├── handlers/        (Phase 1-2+)
│       └── middleware/
├── frontend/                (Phase 4+)
├── database/
│   ├── schema.sql
│   └── seed.sql
├── DEVELOPMENT_PLAN.md
└── README.md
```
