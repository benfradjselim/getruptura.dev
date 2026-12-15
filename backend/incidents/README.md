# Incident survey API

Receives the answers of [getruptura.dev/incidents](https://getruptura.dev/incidents/) and [/en/incidents](https://getruptura.dev/en/incidents/). The pages are static (GitHub Pages); this small Go service runs on a server in Paris behind Caddy at `survey-api.getruptura.dev`:

- Answers in one SQLite file, copied every night (30 copies kept).
- A notification e-mail to contact@getruptura.dev for each answer, through Gmail SMTP with an app password. `[20 min call]` leads the subject when the person accepts a call.
- No cookie, no access log, and the code never reads the client address, so no IP is stored.
- Anti-spam: a hidden trap field (answer dropped silently) and a global limit of 20 answers per 10 minutes (no per-client key kept).

| Endpoint | Use |
|---|---|
| `POST /responses` | Form answer. Redirects (303) to the thank-you page, or returns JSON when `Accept: application/json`. |
| `GET /export.csv` | All answers, with `lang` and `ref` columns. `Authorization: Bearer $EXPORT_TOKEN`. |
| `POST /delete` | `ids=1,2` or `email=...`, for test answers and deletion requests. Same token. |

The pages are built by `python3 backend/pages/build_incidents.py` (French and English from one template). Choice codes there must match `form.go`.

## Build and test

```
go test -race -cover ./...
CGO_ENABLED=0 go build -trimpath -o survey-api ./cmd/survey-api
```

## Install

Files in `deploy/`: the service, the nightly backup service and timer, the Caddyfile and an example environment file.

```
useradd --system --home /var/lib/ruptura-survey --shell /usr/sbin/nologin ruptura-survey
install -m 755 survey-api /usr/local/bin/survey-api
install -d -m 700 -o ruptura-survey -g ruptura-survey /var/backups/ruptura-survey
install -d -m 700 /etc/ruptura-survey && install -m 600 deploy/env.example /etc/ruptura-survey/env   # then fill it
cp deploy/ruptura-survey*.service deploy/ruptura-survey-backup.timer /etc/systemd/system/
systemctl daemon-reload && systemctl enable --now ruptura-survey ruptura-survey-backup.timer
```

Secrets (`EXPORT_TOKEN`, `SMTP_PASSWORD`) exist only in `/etc/ruptura-survey/env` on the server.

Export: `curl -H "Authorization: Bearer $EXPORT_TOKEN" https://survey-api.getruptura.dev/export.csv -o answers.csv`
