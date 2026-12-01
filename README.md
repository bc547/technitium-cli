# technitium-cli

A token-authenticated command-line client for the Technitium DNS Server HTTP API.

> Status: initial implementation. The generic `api get` and `api post` commands can call every normal form-encoded endpoint. Typed, validated commands are being added resource by resource.

## Build

Requires Go 1.24 or newer.

```sh
go test ./...
go build -o technitium-cli ./cmd/technitium-cli
```

## Profiles

The default configuration file is `technitium-cli/config.json` below the operating system user configuration directory. It is created with mode `0600`; its parent directory uses mode `0700`.

Prefer referencing a token environment variable:

```sh
export TECHNITIUM_PRODUCTION_TOKEN='...'

./technitium-cli profile set production \
  --server https://dns.example.net:5380 \
  --token-env TECHNITIUM_PRODUCTION_TOKEN

./technitium-cli profile use production
./technitium-cli profile list
```

A literal token is supported with `--token`, but storing one in the profile file is less safe.

CLI flags override profile values:

```sh
./technitium-cli --profile lab --server https://127.0.0.1:5380 zones list
```

## Commands

Resource commands expose commonly used API endpoints:

```sh
./technitium-cli zones list
./technitium-cli zones create -d zone=example.com -d type=Primary
./technitium-cli zones-records get -d domain=example.com -d zone=example.com
./technitium-cli dnsClient resolve -d server=1.1.1.1 -d domain=example.com -d type=A
```

The generic interface provides immediate coverage when an endpoint has no dedicated command:

```sh
./technitium-cli api get dashboard/stats
./technitium-cli api post zones/create -d zone=example.com -d type=Primary
```

Parameters are repeatable and are form/query encoded, never concatenated into URLs manually. Mutating resource commands use POST. Authentication is sent only as `Authorization: Bearer ...`.

## Global options

```text
--config PATH
--profile NAME
--server URL
--token TOKEN
--timeout DURATION
--insecure
--format json|compact-json
```

Environment variables: `TECHNITIUM_CONFIG`, `TECHNITIUM_PROFILE`, `TECHNITIUM_SERVER`, `TECHNITIUM_TOKEN`, and `TECHNITIUM_TIMEOUT`.

## Security

- TLS verification is enabled by default.
- `--insecure` is an explicit opt-in intended for controlled test environments.
- Tokens are not placed in query strings.
- HTTP responses are capped at 32 MiB.
- Profile files use restrictive permissions on creation.

## License

MIT
