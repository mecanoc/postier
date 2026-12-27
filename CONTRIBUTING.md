# Contributing

You need Go (the version of `go.mod`), Docker and Helm.

```bash
make check              # lint, generated code, unit tests, build
make test-integration   # every test, against the services of compose.test.yaml
make help               # the other targets
```

1. Pick an issue, or open one before a large change.
2. Read [AGENTS.md](AGENTS.md): the rules of the code, for people and for coding agents alike.
3. Open a pull request. Its title follows [Conventional Commits](https://www.conventionalcommits.org) and becomes the commit on `main`.

The wiki is generated: change `docs/wiki`, not the wiki itself. A decision that shapes the project gets a short record in `docs/adr`.

## Releasing

A version is a `v*` tag on `main`, created by an admin. The `release` workflow publishes the image and the chart to GHCR.
