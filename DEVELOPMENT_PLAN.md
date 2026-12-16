# InsightQL Development Plan

## Phase 1: Foundation, Database Schema & Go Backend Setup
- [x] Create `README.md`, `.gitignore`, and `DEVELOPMENT_PLAN.md`
- [x] Design and create `database/schema.sql` (`vendors`, `products`, `employees`, `purchase_orders`, `sales_orders`, `query_history`, PKs, FKs, indexes, `insightql_readonly` role)
- [x] Create `database/seed.sql` (1,200 realistic synthetic business records)
- [x] Initialize Go backend (`go.mod`, `.env.example`, `internal/config/config.go`)
- [x] Implement dual PostgreSQL connection pools (`internal/database/postgres.go`)
- [x] Implement schema & relationship introspection (`internal/database/schema_service.go`)
- [x] Build Phase 1 HTTP server (`/health`, `/api/schema`, `/api/schema/relationships`) and verify build & tests

## Phase 2: Security & Core Backend APIs
- [x] Pure-Go SQL AST parser & validator (`internal/services/sql_validator.go`)
- [x] Read-only query executor with timeout & row limits (`internal/services/query_executor.go`)
- [x] Endpoints: `/api/sql/validate`, `/api/sql/execute`, `/api/dashboard/summary`, `/api/query-history`, `/api/settings`

## Phase 3: AI Orchestration & Tool Calling
- [x] LLM client (`internal/ai/llm_client.go`) for Gemini / OpenAI
- [x] System prompt & 4 backend tools (`inspect_schema`, `get_relationships`, `validate_sql`, `execute_query`)
- [x] Orchestrator loop with step & retry limits (`POST /api/ai/query`)

## Phase 4: SolidJS Frontend Core
- [x] Initialize SolidJS + TypeScript + Tailwind CSS + Axios
- [x] Sidebar layout & light SaaS theme (purple/blue accents)
- [x] Analytics Dashboard, AI Query Workspace, Schema Explorer, Query History, Settings

## Phase 5: Charts, CSV Export & Agentic Workflows
- [x] Chart.js integration & `chart_generator.go`
- [x] CSV export in Query Workspace
- [x] Multi-step comparison workflows, Agent Tool Trace & explanations

## Phase 6: Testing & Final Polish
- [x] Automated test suite covering all 14 security and functional test cases
- [x] Final documentation & deployment guide
