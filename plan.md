# AI-learning-assistant MVP Execution Plan

## Summary

- Goal: deliver a demo-ready MVP that clearly shows frontend/backend separation, microservices, gRPC, RAG, ReAct, Plan-and-Execute, and `eino` orchestration.
- MVP service boundary: `frontend + gateway + user-service + knowledge-service + agent-service + mysql + redis + qdrant`.
- Primary execution order: `contracts and infra -> user-service -> knowledge-service -> agent-service -> gateway -> frontend -> integration and demo hardening`.
- First mandatory end-to-end chain: `Frontend -> Gateway /api/chat -> AgentService.Chat -> KnowledgeService.SearchKnowledge(gRPC) -> answer + citations`.
- ReAct and Plan mode are implemented only after the QA/RAG chain is stable.

## Milestones

### M1. Foundation and Contracts

- Create the root project skeleton: `frontend`, `gateway`, `services/user-service`, `services/knowledge-service`, `services/agent-service`, `proto`, `deploy/compose`, `deploy/migrations`, `scripts`.
- Lock `proto/common`, `proto/user`, `proto/knowledge`, `proto/agent` with package namespace `aila.*.v1`.
- Lock environment variable naming for LLM and Embedding separately.
- Create `docker-compose` baseline for `mysql`, `redis`, `qdrant`, and the business services.
- Acceptance:
  - Directory structure exists.
  - Proto contracts exist.
  - Services can at least start with placeholder entrypoints.

### M2. UserService and Core Data Layer

- Implement MVP tables: `users`, `user_profiles`, `conversations`, `messages`, `knowledge_documents`, `knowledge_document_contents`, `knowledge_chunks`, `study_plans`, `study_plan_items`.
- Implement `GetUserProfile`, `UpdateUserProfile`, `SaveChatHistory`.
- Keep login/register exposed by `gateway`, backed by user data and JWT.
- Seed at least one demo user and one default learning profile.
- Acceptance:
  - Migrations are repeatable.
  - Login returns token.
  - `/api/auth/me` and `/api/profile` return stable data.

### M3. KnowledgeService and RAG Base

- Support only `Markdown` and `TXT` import in MVP.
- Pipeline: read -> clean -> heading-aware chunk -> DashScope Native Embedding -> Qdrant upsert -> MySQL metadata persistence.
- Default chunk strategy: `400-800` Chinese characters with `80-150` overlap and preserved `title_path`, `tags`, `origin_path`.
- Implement `ImportDocument`, `ListDocuments`, `SearchKnowledge`, `GetDocumentChunks`.
- Use lightweight rerank logic only; no separate rerank model in MVP.
- Acceptance:
  - At least five training-camp documents can be imported.
  - Fixed test questions return chunks, scores, and citations.

### M4. AgentService and Workflows

- AgentService only orchestrates and does not own complex business data.
- Implement `Mode Router` with explicit `mode` priority and semantic fallback.
- QA workflow: `Query Rewrite -> Search Knowledge -> Build Context -> Generate Answer -> Format Citations`.
- ReAct tools whitelist: `get_user_profile`, `search_knowledge`, `list_weak_topics`, `get_homework_progress`, `list_course_resources`.
- MVP ReAct uses real `get_user_profile` and `search_knowledge`; the remaining tools may return fixed structured data first.
- Plan workflow uses lightweight `Planner + one enrichment pass`, without nested executor complexity.
- Acceptance:
  - QA returns `citations`.
  - ReAct returns `steps`.
  - Plan returns structured day-based items.

### M5. Gateway API

- Implement external HTTP APIs:
  - `POST /api/auth/register`
  - `POST /api/auth/login`
  - `GET /api/auth/me`
  - `POST /api/chat`
  - `POST /api/analyze`
  - `POST /api/plan`
  - `GET /api/profile`
  - `PUT /api/profile`
  - `POST /api/knowledge/import`
  - `GET /api/knowledge/documents`
  - `POST /api/knowledge/search`
- Use unified response format `{ code, msg, data }`.
- Implement JWT, request ID, structured logging, validation, and panic recovery.
- Non-streaming APIs are required first; SSE is a follow-up enhancement.
- Acceptance:
  - Frontend talks only to Gateway.
  - All MVP APIs can be verified independently.

### M6. Frontend MVP

- Build pages: Login, Chat, Plan, Knowledge, Profile.
- Chat page must render `citations`, `steps`, and `plan` outputs cleanly.
- Knowledge page must support import, document list, and direct search debugging.
- Keep UI simple and reliable for MVP.
- Acceptance:
  - A user can log in, ask one RAG question, run one analysis, and generate one 7-day plan.

### M7. Integration and Demo Hardening

- Prepare fixed demo data and three stable demo scenarios: RAG, ReAct, Plan.
- Add key logs: `request_id`, `user_id`, `service_name`, `latency`, `error_message`.
- Run compose-based end-to-end checks before demo.
- Demo story order:
  - vertical assistant scenario
  - RAG
  - ReAct
  - Plan-and-Execute
  - microservices and gRPC architecture
- Acceptance:
  - `docker compose` can bring up the full stack.
  - The demo script can be replayed reliably.

## Default Technical Decisions

- Frontend: `React + TypeScript + Vite`
- Backend: `Go + Gin + gRPC`
- Database: `MySQL 8`
- Cache: `Redis 7`
- Vector store: `Qdrant`
- LLM: `qwen3.6-plus`
- Embedding: `text-embedding-v4`
- Embedding path: DashScope Native API only, owned by `knowledge-service`
- Default agent parameters:
  - `AGENT_TOP_K=5`
  - `AGENT_MAX_STEPS=4`
  - `AGENT_PLAN_MAX_DAYS=14`
  - `AGENT_ENABLE_QUERY_REWRITE=true`
  - `AGENT_ENABLE_STREAM=true`

## Delivery Rhythm

- Track work in `TODO.md`.
- Before each small task starts, mark it as `IN_PROGRESS`.
- After each small task completes, mark it as `DONE` and note verification.
- After each complete feature milestone is finished, create a git commit and push to `origin master`.
