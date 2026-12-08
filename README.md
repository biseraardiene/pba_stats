# PBA Game Stats

A browser-based application for exploring Philippine Basketball Association
games and statistics. See [DESIGN.md](DESIGN.md) for the product and technical
design.

## Requirements

- Go 1.22 or later

## Run locally

```sh
go run ./cmd/server
```

By default, the server listens on `http://localhost:8080`. Set
`PBA_STATS_ADDR` to change the listen address.

The starter includes:

- `GET /` — browser landing page
- `GET /healthz` — health check
- `GET /api/v1/games` — game list (empty until a data source is connected)
- `GET /api/v1/games/{gameID}` — game details

Run tests with:

```sh
go test ./...
```

The API currently uses an empty in-memory repository. Persistent storage,
provider integration, filters, and statistical views are planned follow-up
work.
