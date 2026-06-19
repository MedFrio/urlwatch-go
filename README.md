# URLWatch

URLWatch est un microservice Go qui vérifie des URLs en parallèle avec un worker pool borné, puis expose les lots via une API REST JSON.

## Commandes

```bash
go build ./...
go vet ./...
go test ./...
go run ./cmd/urlwatch
```

Le serveur écoute par défaut sur `:8080`.

## Endpoints

- `GET /healthz`
- `POST /v1/checks`
- `GET /v1/checks/{id}`

## Exemples curl

```bash
curl http://localhost:8080/healthz
```

```bash
curl -X POST http://localhost:8080/v1/checks \
  -H "Content-Type: application/json" \
  -d '{"urls":["https://go.dev","https://example.invalid"],"options":{"concurrency":2,"timeout_ms":2000}}'
```

```bash
curl http://localhost:8080/v1/checks/b_000001
```

## Logs

Les logs sont produits en JSON via `log/slog`. Le niveau se configure avec `LOG_LEVEL` :

```bash
LOG_LEVEL=debug go run ./cmd/urlwatch
```
