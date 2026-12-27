# MovieFinder Go

Supply `DATABASE_URL` for a dedicated PostgreSQL database and
`TMDB_API_READ_ACCESS_TOKEN` through the project environment. Keep credentials
outside version control and the Docker build context. Local development can
read defaults from the module root’s ignored `.env`. Explicit environment
settings take precedence, including empty values.
Use `make local-up` for
the disposable database in `db/docker-compose.yml`. Confirm the target before
applying migrations with `make db-up`.

Pull requests run Go checks without deployment credentials. A successful push
to main publishes the revision to `ghcr.io/crvouga-organization/moviefinder.app-go`
using the GitHub job token. Publication does not deploy the service or change
a database. Verify the project database and backups before enabling any workers.

For tests, use a fresh, disposable local database. With the local container
ready, run the following from the repository root.

```sh
export DATABASE_URL='postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable'
sed '/^-- migrate:down/,$d' db/migrations/20250617000000_init.sql |
  psql -X -v ON_ERROR_STOP=1 "$DATABASE_URL"
go vet ./...
go test -p 1 ./...
```

TMDB tests use a local HTTP server by default. Set `MOVIEFINDER_LIVE_TMDB=1`
only when deliberately running them with your own TMDB token.
