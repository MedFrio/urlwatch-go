# URLWatch

URLWatch est un microservice Go de verification d'URLs en masse.

## Structure

- `cmd/urlwatch` : point d'entree HTTP.
- `internal/domain` : types metier et interfaces.
- `internal/checker` : verification HTTP.
- `internal/pool` : worker pool concurrent.
- `internal/store` : stockage des lots.
- `internal/api` : handlers HTTP.
