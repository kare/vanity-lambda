# vanity-lambda
[![CI](https://github.com/kare/vanity-lambda/actions/workflows/ci.yaml/badge.svg)](https://github.com/kare/vanity-lambda/actions/workflows/ci.yaml)

Go vanity import server packaged as an AWS Lambda function. It serves the import
paths of [kkn.fi](https://kkn.fi) with
[kkn.fi/vanity](https://github.com/kare/vanity).

- The `go` tool gets the `go-import` tag of the repository.
- Browsers are redirected to the documentation on
  [pkg.go.dev](https://pkg.go.dev).
- The root of the domain is redirected to the VCS URL.

## Configuration
The function needs both environment variables. It does not start if one is
missing or has a value that cannot work, such as a domain with a scheme:

| Variable        | Description                          | Example                   |
|-----------------|--------------------------------------|---------------------------|
| `VANITY_DOMAIN` | Domain of the import paths           | `kkn.fi`                  |
| `VANITY_VCSURL` | URL under which the repositories are | `https://github.com/kare` |

## AWS
The function expects events from an API Gateway HTTP API with the payload format
version 2.0. Use the runtime `provided.al2023` and the architecture `arm64`.

## Development
Run the tests:

```bash
go test ./...
```

Build the deployment package `function.zip`:

```bash
make package
```

## Release
`release.bash` tags the current commit of `main` with a
[semantic version](https://semver.org) and pushes the tag. The CD workflow then
deploys it to production, also when the version is a pre-release.

```bash
./release.bash v1.2.3
```

## License
[BSD 3-Clause](LICENSE)
