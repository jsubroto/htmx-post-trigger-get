# HTMX: POST → custom event → GET fragment

Demo of HTMX firing a POST that triggers a custom event, which a fragment listens for to GET fresh HTML.

## Run

```bash
go run .
# open http://localhost:8080
```

## What it shows

- `hx-post` to `/api/do-something` updates server state
- Server replies `204` with `HX-Trigger: update-count`
- `#data-div` listens for `update-count` and `hx-get`s `/api/get-latest`
- Fragment swap via `hx-swap="outerHTML"`

## Endpoints

- `/` – full page (template "page")
- `/api/do-something` – POST, increments, sets `HX-Trigger`
- `/api/get-latest` – GET fragment (template "data"), `Cache-Control: no-store`
