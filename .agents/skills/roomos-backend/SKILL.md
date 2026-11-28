---
name: roomos-backend
description: Implement or review RoomOS NestJS backend endpoints, shared Zod API contracts, authentication, room queries, and Telegram integration. Use for work in apps/api and related libs/shared contracts; database migrations and billing formulas have dedicated RoomOS skills.
---

# RoomOS backend

Read root `AGENTS.md`. Paths below are relative to the repository root.

## Locate the change

Read the affected module's controller, DTO, service, repository and module registration under `apps/api/src/modules`. Current modules are auth, invoice, payment, room and telegram. Consult [the backend map](references/backend-map.md) for cross-cutting entrypoints and known gaps.

Follow existing controller → service → repository boundaries. For new modules register providers, TypeOrmModule entities and AppModule imports as needed. Do not introduce a generic repository abstraction just to add an endpoint.

## Contracts and HTTP behavior

- Define request/response schemas and inferred types in `libs/shared/src/models`, export through its barrels, then use `createZodDto` in the API. Do not add class-validator DTOs alongside this pipeline.
- Use `@ZodResponse` for raw handler payloads and `ParseUUIDPipe` for UUID route parameters. Service/controller returns raw data; the global interceptor wraps it once as `{ statusCode, message, data }`. Message-only `{ message }` responses have no data field.
- Preserve interceptor registration in `main.ts`: ApiResponseInterceptor first, ZodSerializerInterceptor second; response serialization executes before wrapping. Do not put the response envelope into a DTO meant to describe raw payload.
- Throw Nest HTTP exceptions. Validation uses HTTP 422 with field errors. For new translated `Error.*` keys update the API i18n JSON; do not expose raw DB errors or account secrets.

## Authentication and external integrations

- Bearer auth is the global default. Public routes use `@IsPublic()`; payment API keys use the existing `@Auth` mechanism. Check RolesGuard metadata separately from authentication.
- Public registration assigns Landlord server-side. Refresh reads the active account and current role, revokes the old token and issues a new pair; stored refresh tokens are hashes. Preserve these behaviors when touching auth.
- Existing UUID lookup endpoints are not proof of ownership checks. When implementing access restrictions, inspect account/property relations and query scope; role checks alone do not establish resource ownership.
- Telegram sends real messages via fetch. Mock transport for tests; only send messages when the user has authorized that action. Keep public invoice payload minimal and do not expose entity objects or credentials.
- Read environment keys through `ConfigService<EnvConfig, true>` and update `apps/api/src/config/env.validation.ts` and relevant `.env.example` files when adding configuration. Do not read or print real `.env` secrets for routine code work.

## Validate the change

Build shared before API if contracts changed. Run API build and relevant Jest tests; test changed validation, access decisions and serialization with a harness that installs the relevant production pipeline. Use root AGENTS commands. Report existing failures separately from failures caused by the change.
