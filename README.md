# SkoolEasy Backend

Go backend for the SkoolEasy platform, starting with the teacher app's immediate API needs.

## Current scope

This scaffold is a modular monolith using the Go standard library first. It currently includes initial route skeletons for:

- auth
- teacher profile and dashboard
- timetable
- attendance
- assignments
- notices

## Structure

- `cmd/api`: application entrypoint
- `internal/app`: app bootstrap
- `internal/config`: environment-based config
- `internal/httpserver`: router and response helpers
- `internal/middleware`: shared middleware like auth
- `internal/platform/database`: PostgreSQL connectivity and migration runner
- `internal/modules/*`: domain modules
- `db/migrations`: SQL schema history

## First API surface

- `POST /v1/auth/login`
- `POST /v1/auth/refresh`
- `POST /v1/auth/logout`
- `GET /v1/me`
- `GET /v1/teachers/me/dashboard-stats`
- `GET /v1/teachers/me/timetable/today`
- `GET /v1/teachers/me/attendance`
- `GET /v1/attendance/{id}`
- `PUT /v1/attendance/{id}`
- `GET /v1/teachers/me/assignments`
- `GET /v1/assignments/{id}`
- `POST /v1/assignments`
- `PATCH /v1/assignments/{assignmentId}/submissions/{submissionId}`
- `GET /v1/teachers/me/classes`
- `GET /v1/teachers/me/student-support`
- `GET /v1/teachers/me/attendance-insights`
- `GET /v1/notices`

## Run

```bash
go run ./cmd/api
```

## Database setup

Copy `.env.example` to `.env` or export the values manually.

The backend now supports PostgreSQL configuration through:

- `DATABASE_URL`
- `DATABASE_AUTO_MIGRATE`
- `DATABASE_MIGRATIONS_PATH`

When `DATABASE_AUTO_MIGRATE=true` and `DATABASE_URL` is set, the app will apply SQL files from `db/migrations` during startup.

## Next steps

1. Add repositories and services on top of the new schema.
2. Replace demo handlers with typed request/response DTOs.
3. Add JWT validation and persistent refresh token rotation.
4. Add request logging, CORS, and structured error handling.
5. Generate an OpenAPI spec from the first stable contracts.
