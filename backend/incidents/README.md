# Incident survey API

Receives the answers of [getruptura.dev/incidents](https://getruptura.dev/incidents/) and [/en/incidents](https://getruptura.dev/en/incidents/). The pages are static (GitHub Pages); this function runs on Scaleway in Paris (`fr-par`):

- Serverless Functions (Go) for the endpoint, Serverless SQL Database (PostgreSQL) for the answers, Transactional Email for the notification.
- No cookie. The code never reads the client address, so no IP is stored.
- Anti-spam: a hidden trap field (answer dropped silently) and a global limit of 20 answers per 10 minutes (no per-client key kept).

| Endpoint | Use |
|---|---|
| `POST /responses` | Form answer. Redirects (303) to the thank-you page, or returns JSON when `Accept: application/json`. |
| `GET /export.csv` | All answers, with `lang` and `ref` columns. `Authorization: Bearer $EXPORT_TOKEN`. |
| `POST /delete` | `ids=1,2` or `email=...`, for test answers and deletion requests. Same token. |

The pages are built by `python3 backend/pages/build_incidents.py` (French and English from one template). Choice codes there must match `form.go`.

## Tests

```
go test -race -cover .                                  # unit tests
TEST_DATABASE_URL=postgres://... go test -run PGStore . # store, against a real PostgreSQL
```

## Configuration

| Variable | Secret | Value |
|---|---|---|
| `DATABASE_URL` | yes | Connection string of the Serverless SQL database |
| `EXPORT_TOKEN` | yes | Long random string (`openssl rand -hex 32`) |
| `TEM_SECRET_KEY` | yes | Secret key of an API key allowed to send e-mail |
| `SCW_PROJECT_ID` | no | Project id |
| `NOTIFY_FROM` / `NOTIFY_TO` | no | `survey@getruptura.dev` / `contact@getruptura.dev` |
| `ALLOWED_ORIGINS` | no | `https://getruptura.dev`, plus the preview origin while testing |

## Deploy (Scaleway CLI)

```
scw sdb-sql database create name=incidents cpu-min=0 cpu-max=1 region=fr-par
scw function namespace create name=survey region=fr-par
cd backend/incidents && zip -r ../incidents.zip . -x 'cmd/*' '*_test.go'
scw function function create namespace-id=<ns> name=incidents runtime=go123 handler=Handle \
  min-scale=0 max-scale=2 memory-limit=128 http-option=redirected region=fr-par \
  environment-variables.SCW_PROJECT_ID=<project> environment-variables.ALLOWED_ORIGINS=https://getruptura.dev \
  secret-environment-variables.0.key=DATABASE_URL secret-environment-variables.0.value=<url> ...
scw function function deploy function-id=<id> zip-file=../incidents.zip runtime=go123
scw function domain create function-id=<id> hostname=survey-api.getruptura.dev
```

DNS (Porkbun): `survey-api` CNAME to the function's domain; the SPF and DKIM records Transactional Email gives for `getruptura.dev`.
