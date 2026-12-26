# gorify

`gorify` is a strict, opinionated Go linter. It enforces a single, non-configurable code style and
set of architectural guidelines, so that Go projects can stay consistent without per-project lint
configuration.

## Motivation

Linters are most useful when they encode a clear, shared standard instead of a growing matrix of
configurable rules. `gorify` deliberately has no config files and no rule selection flags.

Every run applies the same fixed ruleset, covering naming, file layout, imports, branching, error
messages, formatting, and test organization. This makes it easy to adopt as a codestyle/guideline
for futureproof and agentic projects.

## Usage

```sh
gorify [path]      # lint the directory tree at path (default: ".")
gorify -list       # list available rules
gorify -json       # emit diagnostics as JSON
```

`gorify` always lints `_test.go` files as well. Exit codes are `0` for a clean run, `1` when diagnostics are found, and `2` when loading or parsing fails.

## Building

```sh
make build      # builds bin/gorify
make test       # runs the test suite
make lint       # builds and lints this repository
make install    # installs gorify to $GOBIN (default: GOPATH/bin)
make clean      # removes build output
```

## License

This project is licensed under the [MIT](./LICENSE.txt) license.

