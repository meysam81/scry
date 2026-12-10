# Contributing

Thanks for looking. Scry is a small project with one maintainer, so a little coordination saves
both of us time.

- **Bugs:** open an issue with the command you ran, what you expected and what happened. A fix is
  welcome as a pull request.
- **Features:** open an issue first. Not every idea fits, and it is better to find out before you
  write the code.
- **Security:** never in a public issue. See [SECURITY.md](SECURITY.md).

## Run it locally

You need Go (the version in `go.mod`). [`just`](https://just.systems) is optional; the recipes
below are plain `go` commands.

```sh
go build -o scry .
./scry crawl https://example.com --max-pages 5
```

Please point test crawls at a site you own or at `example.com`.

## Pull requests

- Keep a pull request to one change, with tests for what it changes.
- Run `go test -race ./...` and `golangci-lint run ./...` before you push (`just check` runs the
  linter and the tests). Formatting for Markdown and YAML is Prettier, through `bunx prettier`
  after a `bun install`.
- `.pre-commit-config.yaml` lists the hooks CI relies on; `pre-commit install` runs them on each
  commit.
- Write commit messages as [Conventional Commits](https://www.conventionalcommits.org)
  (`fix: ...`, `feat: ...`): releases and the changelog are generated from them.
- A new audit check goes into the [checks catalogue](docs/checks-catalog.md) in the same pull
  request, and a new setting into [docs/configuration.md](docs/configuration.md).

## License

By contributing you agree that your contribution is licensed under the
[Apache License 2.0](LICENSE), the license of this project.
