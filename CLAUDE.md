# bidcore

Project conventions for Claude Code.

## Language & Module

- Go 1.26+
- Module: `github.com/fuzicheng/bidcore`
- All prices are `int64` in micros (1 USD = 1,000,000)

## Structure

- `pkg/` — public library packages (zero external deps)
- `internal/` — private helpers
- `cmd/` — standalone binaries (Phase 2)
- `examples/` — runnable usage examples
- `testdata/` — golden test fixtures

## Style

- Standard `gofmt`
- Table-driven tests
- No comments unless the WHY is non-obvious
- Exported types get single-line GoDoc

## Test

```
go test ./... -race
go test ./pkg/auction -bench=. -benchmem
```
