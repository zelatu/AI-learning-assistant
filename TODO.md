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

- `TODO` Create MySQL migrations for `knowledge_documents`, `knowledge_document_contents`, and `knowledge_chunks`.
- `TODO` Implement document import pipeline for Markdown and TXT.
- `TODO` Implement chunking with heading awareness and overlap.
- `TODO` Implement DashScope Native embedding client placeholder/integration point.
- `TODO` Implement Qdrant persistence and `SearchKnowledge`.
- `TODO` Expose gateway knowledge APIs.
- `TODO` Verify document import and search with citations.
- `TODO` Commit and push Feature 2.

## Feature 3 - Agent MVP

- `TODO` Implement agent mode router.
- `TODO` Implement QA workflow with citations.
- `TODO` Implement ReAct workflow with tool steps.
- `TODO` Implement Plan workflow with structured day-based output.
- `TODO` Persist chat history through `user-service`.
- `TODO` Expose gateway chat, analyze, and plan APIs.
- `TODO` Verify QA, ReAct, and Plan end to end.
- `TODO` Commit and push Feature 3.

## Feature 4 - Frontend MVP

- `TODO` Build application shell and route structure.
- `TODO` Build login page and auth state handling.
- `TODO` Build chat page with mode-aware result rendering.
- `TODO` Build knowledge page with import and search forms.
- `TODO` Build plan and profile pages.
- `TODO` Verify frontend to gateway integration for core flows.
- `TODO` Commit and push Feature 4.

## Feature 5 - Integration and Demo

- `TODO` Create Docker Compose baseline for local development.
- `TODO` Add env examples and startup notes.
- `TODO` Prepare demo seed data and fixed evaluation questions.
- `TODO` Run end-to-end verification across the full stack.
- `TODO` Update docs if implementation diverges from design.
- `TODO` Commit and push Feature 5.
