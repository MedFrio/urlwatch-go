# Design

Le projet est découpé en packages internes pour séparer les responsabilités. `domain` contient les types métier, les erreurs et les interfaces `Checker` et `Store`. `checker` implémente les appels HTTP réels, `pool` contient le moteur concurrent, `store` fournit une persistance mémoire, et `api` traduit le domaine en HTTP/JSON. `cmd/urlwatch` reste mince et ne fait que câbler les dépendances.

Le worker pool dans `internal/pool` borne la concurrence avec `concurrency` workers. Les URLs sont distribuées via un channel `jobs` non bufferisé pour exercer une pression naturelle sur le producteur, tandis que `results` est bufferisé à la taille du lot afin que les workers puissent terminer sans attendre le collecteur. Les résultats sont replacés dans l'ordre initial grâce à leur index. Les échecs partiels sont conservés dans le batch sous forme de `CheckResult{OK:false, Error:...}`.

Les fuites de goroutines sont évitées en fermant `jobs` après distribution, en fermant `results` après `WaitGroup.Wait`, et en surveillant `ctx.Done()` dans les workers et le producteur. Chaque URL a un timeout propre via `context.WithTimeout`, et l'API crée aussi un timeout global calculé selon le nombre de vagues de workers.

Les erreurs métier sont explicites : `ErrBatchNotFound` est une sentinelle du store, et `ValidationError` transporte le champ invalide. La couche API utilise `errors.Is` et `errors.As` pour convertir ces erreurs en `404 batch_not_found` ou `400 invalid_request`.

Go est adapté ici parce que les goroutines et channels rendent le worker pool simple, `net/http` et `httptest` couvrent le backend sans framework obligatoire, et les interfaces minimales facilitent les tests avec mocks. Une limite ressentie est la verbosité de la gestion d'erreurs et du routage manuel avec `net/http`.
