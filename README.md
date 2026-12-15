<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## Fluxen Queue API

For local PostgreSQL 18, copy the PostgreSQL settings from `.env.example` into `.env` and set `POSTGRES_PASSWORD` to a generated URL-safe password, such as a random hexadecimal string. The example `DATABASE_URL` uses the same settings as Compose. Set `POSTGRES_PORT` to a different port if port 5432 is already in use.

```sh
docker compose up --build --wait postgres
```

Compose binds PostgreSQL to `127.0.0.1` and keeps the database in the `postgres-data` volume. The database name, username, and password initialize a new volume on its first start. Run `docker compose stop postgres` to stop the service while keeping its data.

Configure `APP_KEY` in `.env`, then run the migrations and start the API. If you use an existing PostgreSQL instance, set `DATABASE_URL` to its connection string.

```sh
go run . migrate
go run . serve
```

Send JSON bodies with `Content-Type: application/json`. After login, use `Authorization: Bearer <access_token>` on protected endpoints. A token lasts 24 hours. Logging out revokes the token used for that request.

| Method and path | Body or query | Success |
| --- | --- | --- |
| `POST /api/auth/register` | `name`, `email`, `password` | `201` with the user |
| `POST /api/auth/login` | `email`, `password` | `200` with `access_token`, `token_type`, `expires_at` |
| `GET /api/auth/me` | Bearer token | `200` with the current user |
| `POST /api/auth/logout` | Bearer token | `204` |
| `POST /api/jobs` | `type`, `payload`, optional `queue` and `priority` | `201` with a `pending` job |
| `GET /api/jobs` | Optional `queue`, `status`, and `page` | `200` with 25 jobs per page, newest first |
| `GET /api/jobs/{id}` | Bearer token | `200` with the job |
| `PATCH /api/jobs/{id}` | Any of `type`, `payload`, `queue`, or `priority` | `200` with the updated job |
| `DELETE /api/jobs/{id}` | Bearer token | `204` after canceling the job |
| `GET /api/queues` | Optional `page` | `200` with per-status job counts for up to 25 queues per page |

Registration requires a password of at least 12 characters and at most 72 bytes. Job, queue, and worker routes require authentication and are scoped to the current user. A `payload` is a JSON object. Job types, queue names, and worker IDs start with a letter or digit and accept up to 100 ASCII letters, digits, and `._:-` characters. The job create and update endpoints accept request bodies up to 64 KiB.

```json
{
  "queue": "notifications",
  "type": "email.send",
  "priority": 20,
  "payload": { "recipient_id": 42 }
}
```

Jobs enter the `default` queue when no queue is supplied. A named queue appears in `GET /api/queues` once a job uses that name. Priority is an integer from `0` to `100` and defaults to `0`. Workers receive higher-priority jobs first, with older jobs first at equal priority. `GET /api/jobs` accepts `pending`, `running`, `completed`, `failed`, and `canceled` as status filters.

Only pending jobs can be edited or canceled. `PATCH` replaces the payload when one is supplied. Cancellation keeps the record accessible as `canceled` and returns `204` again if the same job is already canceled. Requests to edit or cancel an ineligible job return `409`. Cross-account job IDs return `404`.

### External workers

Run workers alongside your application code and use an account bearer token that can access the jobs they handle. Each worker calls the claim endpoint when it has capacity, with the queue it serves and the job types it can process. Multiple workers can poll the same queue concurrently. Workers should back off between empty polls.

| Method and path | Body | Success |
| --- | --- | --- |
| `POST /api/worker/claims` | `worker_id`, `types` (1–32 names), optional `queue` (defaults to `default`) | `201` with `data.job` and `data.lease_token`, or `204` when no matching job is available |
| `PATCH /api/worker/claims/{id}/lease` | `lease_token` | `200` with the job and its refreshed `lease_expires_at` |
| `POST /api/worker/claims/{id}/outcome` | `lease_token`, `status` (`completed` or `failed`), optional `result` object for completed jobs or `error` and `retry` for failed jobs | `200` with the job after the transition |

For example, a worker that sends email can claim its next job with `POST /api/worker/claims`.

```json
{"queue":"notifications","worker_id":"mailer-1","types":["email.send"]}
```

A claim moves the job to `running`, increments `attempts`, and issues a private lease token. Use both the returned job ID and that token to renew the 60-second lease or report the outcome. Renew before the deadline for long-running jobs. An expired or replaced token returns `409` for renewal or reporting.

To acknowledge a completed job, send the following body to `POST /api/worker/claims/{id}/outcome`.

```json
{"lease_token":"<lease_token>","status":"completed","result":{"sent":true}}
```

For a retryable failure, report `{"lease_token":"<lease_token>","status":"failed","error":"Upstream service unavailable","retry":true}`. This puts the job back in `pending` when it has attempts remaining. A later poll can also reclaim a job whose lease expired. Jobs have up to three attempts. Once the limit is reached, a failure report ends the job immediately, and an expired lease is finalized as `failed` on a subsequent poll of the queue.

The queue stores work in PostgreSQL and survives an API restart. Retries can execute a job more than once, so use the job ID as the idempotency key for side effects.

### Response format

Successful JSON responses contain `success: true` and `data`. A paginated response puts the rows in `data` and includes `current_page`, `last_page`, `per_page`, and `total` under `meta`.

```json
{"success":true,"data":[],"meta":{"current_page":1,"last_page":1,"per_page":25,"total":0}}
```

Error responses contain `success: false` and a readable `message`. Validation failures also include `errors`, which maps each invalid field to its messages.

```json
{"success":false,"message":"The payload must be a JSON object.","errors":{"payload":["The payload must be a JSON object."]}}
```

Logout, job cancellation, and an empty worker poll return `204 No Content` with an empty body.

Regenerate the OpenAPI contract with `npm run openapi:generate`.

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
