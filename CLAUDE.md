# Agent Instructions

- Everything in this repo is written in English.
- Work on a `<type>/<slug>` branch and open a pull request. Squash-merge it when CI is green.
- Do not push to `main`, force-push, create tags or change repo settings unless asked.
- Gate: `test -z "$(gofmt -l .)" && go vet ./... && go test -race ./...`
- `bin/`, `sums.go` and `third_party/fagus/` are changed only by `scripts/update.sh`.
- A change that users of the module notice goes into `CHANGELOG.md`.
