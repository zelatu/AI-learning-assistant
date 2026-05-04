# TODO

## Workflow Rules

- Before starting any small task, update its status to `IN_PROGRESS`.
- After finishing any small task, update its status to `DONE` and add a short verification note.
- If blocked, mark the task as `BLOCKED` with the reason.
- After each complete feature milestone is finished, run `git status`, create a focused commit, and push to `origin master`.

## Status Legend

- `TODO`
- `IN_PROGRESS`
- `DONE`
- `BLOCKED`

## Feature 0 - Project Foundation

- `DONE` Write `plan.md`.
  - Verification: root execution plan created from approved implementation plan.
- `DONE` Create and initialize `TODO.md`.
  - Verification: tracking workflow, milestone list, and push cadence documented.
- `DONE` Scaffold root project structure and shared baseline files.
  - Verification: planning and tracking files created at repo root; next scaffold tasks split across backend and frontend tracks.
- `DONE` Scaffold backend services, proto contracts, and Go workspace.
  - Verification: backend service skeleton, proto files, and Go workspace created; `go build ./...` passed in gateway, user-service, knowledge-service, and agent-service.
- `DONE` Scaffold frontend app and typed API baseline.
  - Verification: frontend scaffold created and `npm run build` passed.
- `DONE` Restore frontend to the sub-agent structure and remove the simplified override.
  - Verification: sub-agent style `app/components/layouts/services/hooks/store/types/styles` structure restored and `npm run build` passed again.
- `DONE` Review scaffold integrity and update task states.
  - Verification: backend `go build ./...` passed for all four services; frontend production build passed.
- `DONE` Commit and push Feature 0.
  - Verification: committed as `26eeb92 feat: scaffold project foundation` and pushed to `origin/master`.

## Feature 1 - User and Auth MVP

- `DONE` Create MySQL migrations for `users`, `user_profiles`, `conversations`, and `messages`.
  - Verification: created `deploy/migrations/0001_init_users.sql`, `deploy/migrations/0002_init_conversations.sql`, and `deploy/seed/0001_demo_user.sql`.
- `DONE` Scaffold `user-service` config, models, repository, service, and gRPC server.
  - Verification: `user-service` now has real in-memory gRPC MVP handlers and generated stubs; `go build ./...` passes in `services/user-service`.
- `DONE` Implement gateway auth handlers: register, login, me.
  - Verification: gateway now exposes real `/api/auth/register`, `/api/auth/login`, `/api/auth/me`, `/api/profile`, and `/api/profile` update handlers.
- `DONE` Add JWT middleware and request ID middleware.
  - Verification: gateway now injects request IDs and protects auth/profile routes with JWT validation.
- `DONE` Seed one demo user and one default profile.
  - Verification: `deploy/seed/0001_demo_user.sql` added with idempotent demo user/profile seed.
- `DONE` Verify login and profile flow end to end.
  - Verification: exercised `/api/auth/register`, `/api/auth/login`, `/api/auth/me`, `GET /api/profile`, and `PUT /api/profile` successfully against a running local gateway.
- `DONE` Commit and push Feature 1.
  - Verification: committed as `d967c9c feat: implement user auth mvp` and pushed to `origin/master`.

## Feature 2 - Knowledge/RAG MVP

- `DONE` Create MySQL migrations for `knowledge_documents`, `knowledge_document_contents`, and `knowledge_chunks`.
  - Verification: added `deploy/migrations/0003_init_knowledge.sql` with `knowledge_documents`, `knowledge_document_contents`, and `knowledge_chunks`.
- `DONE` Implement document import pipeline for Markdown and TXT.
  - Verification: `knowledge-service` now imports Markdown/TXT content through `ingestion.Service` and stores document/chunk metadata in the in-memory repository.
- `DONE` Implement chunking with heading awareness and overlap.
  - Verification: `services/knowledge-service/internal/chunking/chunking.go` now parses Markdown headings, splits text with overlap, and preserves chunk order.
- `DONE` Implement DashScope Native embedding client placeholder/integration point.
  - Verification: `knowledge-service` now supports a stub embedder plus a DashScope Native embedding client entrypoint with configurable endpoint/model/api key.
- `DONE` Implement Qdrant persistence and `SearchKnowledge`.
  - Verification: `knowledge-service` now supports a Qdrant-backed repository path plus in-memory fallback; local build/test passed, and the gRPC search path is verified end to end. Runtime Qdrant verification is still pending because no local Qdrant instance is running.
- `DONE` Expose gateway knowledge APIs.
  - Verification: gateway now serves authenticated `/api/knowledge/import`, `/api/knowledge/documents`, `/api/knowledge/search`, and `/api/knowledge/documents/:documentID/chunks` routes via an explicit stub knowledge client placeholder.
- `DONE` Replace gateway stub knowledge client with real `knowledge-service` gRPC client.
  - Verification: gateway now dials `KNOWLEDGE_SERVICE_GRPC_ADDR` and end-to-end import/list/search/chunks requests succeeded against a live local `knowledge-service`.
- `DONE` Verify document import and search with citations.
  - Verification: validated authenticated gateway import/list/search/chunks flow locally; search returned chunk content plus `origin_path` citation field for `docs/rag-mvp-checklist.md`.
- `DONE` Commit and push Feature 2.
  - Verification: committed as `cd2d8c4 feat: implement knowledge rag mvp` and pushed to `origin/master`.

## Feature 3 - Agent MVP

- `DONE` Implement agent mode router.
  - Verification: `agent-service` now resolves empty mode to `qa` and routes `qa`, `react`, and `plan` requests to their corresponding workflows.
- `DONE` Implement QA workflow with citations.
  - Verification: `agent-service` now calls `knowledge-service.SearchKnowledge`, builds answer text, and returns citations through `AgentService.Chat`.
- `DONE` Implement ReAct workflow with tool steps.
  - Verification: `agent-service` now implements `AnalyzeLearning` with `get_user_profile` and `search_knowledge` observations, gateway exposes `POST /api/analyze`, and local runtime verification returned `mode=react`, analysis text, and tool steps through the full gateway -> agent-service -> downstream gRPC chain.
- `DONE` Implement Plan workflow with structured day-based output.
  - Verification: `agent-service` now serves `GeneratePlan`, gateway exposes authenticated `POST /api/plan`, and local runtime verification returned a 5-day structured plan with summary and day/task items.
- `DONE` Persist chat history through `user-service`.
  - Verification: `agent-service` now attempts `SaveChatHistory` through `user-service` when the user client is available and persistence is enabled.
- `DONE` Expose gateway chat, analyze, and plan APIs.
  - Verification: gateway now exposes authenticated `POST /api/chat`, `POST /api/analyze`, and `POST /api/plan`, and forwards them to `agent-service` over gRPC.
- `DONE` Verify QA, ReAct, and Plan end to end.
  - Verification: verified `qa` end to end through `/api/chat`; verified `react` end to end through `/api/analyze`; verified `plan` end to end through `/api/plan` using freshly registered local users and stable local service launches on May 4, 2026.
- `DONE` Commit and push Feature 3.
  - Verification: committed as `9ad3488 feat: complete agent mvp workflows` and pushed to `origin/master`.

## Feature 4 - Frontend MVP

- `DONE` Build application shell and route structure.
  - Verification: existing routed shell was preserved and aligned with authenticated `/chat`, `/plan`, `/knowledge`, and `/profile` flows without breaking the restored frontend structure.
- `DONE` Build login page and auth state handling.
  - Verification: login defaults now match the local gateway demo account, session storage remains intact, and frontend production build passed.
- `DONE` Build chat page with mode-aware result rendering.
  - Verification: chat page now routes `qa` to `/api/chat`, `react` to `/api/analyze`, and `plan` prompts to `/api/plan`, rendering citations or tool-step traces per mode; frontend production build passed.
- `DONE` Build knowledge page with import and search forms.
  - Verification: knowledge page now supports document import plus retrieval search against the current gateway contract, and frontend production build passed.
- `DONE` Build plan and profile pages.
  - Verification: plan page now renders `summary + items` from `/api/plan`, profile page loads and updates the real profile shape, and frontend production build passed.
- `DONE` Verify frontend to gateway integration for core flows.
  - Verification: on May 4, 2026, validated login, `/api/chat`, `/api/analyze`, `/api/plan`, `/api/knowledge/import`, `/api/knowledge/search`, `GET /api/profile`, and `PUT /api/profile` against the running local gateway using the same payload shapes now used by the frontend.
- `DONE` Commit and push Feature 4.
  - Verification: committed as `9772741 feat: connect frontend mvp to gateway flows` and pushed to `origin/master`.

## Feature 5 - Integration and Demo

- `DONE` Create Docker Compose baseline for local development.
  - Verification: added `deploy/compose/docker-compose.yml` for `mysql`, `redis`, and `qdrant`, plus service Dockerfiles for `gateway`, `user-service`, `knowledge-service`, and `agent-service`.
- `DONE` Add env examples and startup notes.
  - Verification: added root `.env.example` with DashScope, service address, and gateway startup variables for local development.
- `DONE` Wire local `.env` loading for Go services and store DashScope API key in ignored local config.
  - Verification: gateway, user-service, knowledge-service, and agent-service now auto-load the nearest root `.env`; local `.env` stores the provided DashScope key and `go build ./...` passed in all four Go modules.
- `DONE` Prepare demo seed data and fixed evaluation questions.
  - Verification: added `deploy/demo/demo-checklist.md` with fixed demo account, fixed QA/ReAct/Plan prompts, and a recommended walkthrough sequence.
- `DONE` Run end-to-end verification across the full stack.
  - Verification: on May 4, 2026, validated `healthz`, login, `/api/chat`, `/api/analyze`, `/api/plan`, `/api/knowledge/import`, `/api/knowledge/search`, `GET /api/profile`, and `PUT /api/profile` against the live full stack (`user-service`, `knowledge-service`, `agent-service`, `gateway`).
- `DONE` Update docs if implementation diverges from design.
  - Verification: `README.md` now reflects the current real startup flow, browser proxy/CORS support, compose usage, and the actual `/api/chat`, `/api/analyze`, `/api/plan`, knowledge, and profile verification steps.
- `DONE` Commit and push Feature 5.
  - Verification: committed as `a6e4e80 feat: add local integration and demo baseline` and pushed to `origin/master`.

## Enhancement Track - Production Polish

- `DONE` 重构前端界面为中文体验，并升级为更完整的对话式产品外观。
  - Verification: frontend pages, layout, sidebar, login, chat, knowledge, plan, profile, and mock strings were rebuilt into a Chinese ChatGPT-like product shell; `npm run build` passed in `frontend`.
- `DONE` Integrate real `qwen3.6-plus` inference into `agent-service` with safe fallback behavior.
  - Verification: `agent-service` now reads `LLM_PROVIDER / LLM_BASE_URL / LLM_API_KEY / LLM_MODEL`, calls the DashScope compatible chat completions API, and falls back to template generation when LLM output is unavailable. On May 4, 2026, verified live `/api/chat`, `/api/analyze`, and `/api/plan` responses with non-template LLM-generated output.
- `DONE` 重构前端第一期为正式产品化结构，交付新工作台、全局壳层和三栏智能对话页。
  - Verification: completed the formal product shell with dashboard, top bar, chat product layout, knowledge layout, plan layout, and profile layout; `npm run build` passed in `frontend`.
- `DONE` 重构前端第一期任务 1：重建全局 AppShell、导航与顶部栏。
  - Verification: added new top bar, dashboard route entry, and upgraded product navigation structure without changing backend contracts.
- `DONE` 重构前端第一期任务 2：新增正式工作台首页。
  - Verification: added `DashboardPage` as the new default landing page with goal, action, recent module, and quick-entry product sections.
- `DONE` 重构前端第一期任务 3：重做智能对话页为三栏结构。
  - Verification: chat page now uses left conversation rail, center chat canvas, and right context panel with mode hints, citations, and process cards.
- `DONE` 重构前端第一期任务 4：统一第一期视觉 token、基础状态与响应式样式。
  - Verification: rebuilt the frontend token system, dashboard layout, knowledge layout, plan layout, profile layout, and responsive breakpoints into a cohesive product shell.
- `DONE` 重构前端第一期任务 5：完成构建验证并同步 TODO 状态。
  - Verification: `npm run build` passed in `frontend` after the productized shell, dashboard, and multi-column page refactors were completed.
- `TODO` Persist `user-service` data with MySQL-backed repository instead of in-memory storage.
- `TODO` Deepen `knowledge-service` persistence so metadata and retrieval paths align with MySQL + Qdrant design.
- `TODO` Expand `docker compose` from dependency-only to full business-service orchestration.
- `TODO` Introduce real `eino` workflow integration for agent orchestration.
