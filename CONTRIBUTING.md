# Contributing to goichi-orm

Thanks for taking the time to contribute.

## Getting started

```bash
git clone https://github.com/goichi-dev/goichi-orm.git
cd goichi-orm
go test ./...
```

goichi-orm requires Go 1.27 or later and has no dependencies. Please keep it
that way: drivers, sqlx and anything else the tests need belong in the `itest`
module.

## Quality gate

CI runs the same checks:

```bash
gofmt -l .                 # must print nothing
go vet ./...
staticcheck ./...
go test -race ./...
(cd itest && go vet ./... && staticcheck ./... && go test ./...)
go mod tidy && (cd itest && go mod tidy)   # must change nothing
```

## Tests against real databases

A green unit test proves little about SQL. Every change that touches what is
sent to a database needs a test in `itest` that runs on Postgres, MySQL,
MariaDB and SQLite (the first three are skipped when their `GOICHI_ORM_*` variable is not set; CI
sets all three). Show in the pull request that the new test fails without your
change.

Changes to the placeholder reader (`params.go`) also need:

- a case in `TestBind` or `TestBindRefuses`,
- a run of `go test -fuzz FuzzBind -fuzztime 2m`,
- when it is about how a server reads SQL, an item in
  `TestPlaceholdersAsTheServerReadsThem`.

## Commits and pull requests

- Commit messages are short imperative sentences: `Add Upsert`, `Fix E-string
  escapes`.
- One topic per pull request. Say what you checked and what you observed.

## Reporting bugs

The most useful report has the database and version, the driver, the query
as written, the error or wrong result, and the smallest program that shows it.
Leave out real data.
