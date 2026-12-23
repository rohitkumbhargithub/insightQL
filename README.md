# InsightQL – Natural Language to SQL Analytics Dashboard

InsightQL is an AI-powered Business Intelligence (BI) platform that converts plain-English business questions into **validated, read-only PostgreSQL queries**, executes them safely, and renders interactive tables and Chart.js visualizations.

## Tech Stack
- **Frontend:** SolidJS, TypeScript, Tailwind CSS v4, Chart.js, Axios
- **Backend:** Go (Golang), `chi/v5`, `pgx/v5`, pure-Go PostgreSQL SQL Validator
- **Database:** PostgreSQL (`insightql_demo` — 1,200 synthetic business records)
- **AI:** Gemini (`gemini-3.5-flash-lite`) or OpenAI (`gpt-4o-mini`) via Function / Tool Calling

---

## Prerequisites
- **Go** 1.22+ (`go version`)
- **Node.js** 18+ (`node --version`)
- **PostgreSQL** 15+ (local installation or Docker Desktop)

---

## Setup & Running Locally

### Option A: One-Command Startup with Docker Compose
1. Ensure [backend/.env](file:///c:/Rohit/insightQL/backend/.env) exists (copy from `backend/.env.example`) and has your `GEMINI_API_KEY` or `OPENAI_API_KEY`.
2. Start PostgreSQL (auto-seeded with `schema.sql` & `seed.sql`), the Go backend, and the SolidJS frontend:
   ```powershell
   docker compose up --build
   ```
3. Open **http://localhost:5173** in your browser.

---

### Option B: Run Services Individually

#### 1. Start PostgreSQL & Seed `insightql_demo`
Using Docker (on port `5439`):
```powershell
docker run --name insightql-pg -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=insightql_demo -p 5439:5432 -d postgres:16
Get-Content database/schema.sql | docker exec -i insightql-pg psql -U postgres -d insightql_demo
Get-Content database/seed.sql | docker exec -i insightql-pg psql -U postgres -d insightql_demo
```

### 2. Configure `backend/.env`
Copy `backend/.env.example` to `backend/.env`, match your PostgreSQL port/password, and add your `GEMINI_API_KEY` (or `OPENAI_API_KEY`):
```powershell
Copy-Item backend/.env.example backend/.env
```

### 3. Start the Go Backend (`http://localhost:8080`)
```powershell
cd backend
go mod tidy
go run ./cmd/server
```

### 4. Start the SolidJS Frontend (`http://localhost:5173`)
```powershell
cd frontend
npm install
npm run dev
```

---

## API Endpoints
- `GET /health` — Backend & PostgreSQL status + active `database_name`
- `POST /api/ai/query` — Agentic AI tool-calling pipeline (`inspect_schema`, `get_relationships`, `validate_sql`, `execute_query`)
- `GET /api/schema` — Allowlisted table & column metadata
- `GET /api/schema/relationships` — Foreign-key relationships
- `POST /api/sql/validate` — Independent SQL AST/structural validation
- `POST /api/sql/execute` — Read-only SQL execution + automatic Chart.js config
- `GET /api/dashboard/summary` — KPIs, 6-month revenue trend, recent queries
- `GET /api/query-history` — Query audit log
- `GET /api/settings` — Active AI & query guardrail settings

---

## Security Architecture
1. **Single `SELECT` / `WITH ... SELECT` Enforcement:** Blocks `INSERT`, `UPDATE`, `DELETE`, `DROP`, `ALTER`, `TRUNCATE`, and multi-statement injection.
2. **Table & Column Allowlists:** Only `vendors`, `products`, `employees`, `purchase_orders`, and `sales_orders` are accessible; `query_history`, `pg_catalog`, and `information_schema` are blocked.
3. **Unsafe Function Blocking & `LIMIT` Cap:** Blocks `pg_sleep`, `dblink`, `pg_read_file`, etc., and caps returned rows (`MAX_QUERY_ROWS=500`).
4. **Dedicated Read-Only PostgreSQL Role:** `insightql_readonly` has `SELECT`-only grants on the 5 business tables.
5. **Statement Timeout:** Queries run inside `context.WithTimeout` (`QUERY_TIMEOUT_MS=5000`).

---

## Running Automated Tests
**Backend (all 14 security, AI orchestrator, config, schema & chart tests):**
```powershell
cd backend
go vet ./...
go test -v ./...
```

**Frontend (TypeScript check & Vite production bundle):**
```powershell
cd frontend
npm run build
```
