# Contributing

1. Use Go stable.
2. Keep `internal/resource` and `internal/model` free of tview/tcell imports.
3. Confirm Resource Graph tables, ARM properties and Graph fields on Microsoft Learn before adding a client method.
4. Add fixtures under `testdata/fixtures` with fictional names and GUIDs of the form `00000000-0000-0000-0000-0000000000NN`.
5. Run `go test -race ./...` and `make lint`.
6. Use Conventional Commits.
7. Never point contract tests at a work tenant.
