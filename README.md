# E2Engine CLI

Command-line interface for E2Engine.

Part of [E2Engine](https://e2engine.dev), an open-source platform for declarative end-to-end testing.

Detailed documentation for the E2Engine CLI is available at [https://e2engine.dev/docs/using-e2engine/cli/](https://e2engine.dev/docs/using-e2engine/cli/).

This module provides the E2Engine command-line application for managing and running E2Engine resources using local E2Engine services.

## Installation

### macOS

Install E2Engine using Homebrew:

```bash
brew install --cask e2engine/tap/e2engine
```

### Linux

Download the appropriate `.deb` or `.rpm` package for your architecture from the [latest GitHub release](https://github.com/e2engine/cli/releases/latest).

Debian/Ubuntu:

```bash
sudo apt install ./e2engine_*.deb
```

Fedora/RHEL:

```bash
sudo dnf install ./e2engine_*.rpm
```

### Windows

Install E2Engine using Scoop:

```powershell
scoop bucket add e2engine https://github.com/e2engine/scoop-bucket
scoop install e2engine
```

## Build

```bash
make build-cli
```

Development builds target the local telemetry service at `http://127.0.0.1:3000`.
Use `make build-cli BUILD_PROFILE=production VERSION=<version>` to embed
`https://telemetry.e2engine.dev` in a production binary. GoReleaser releases
already embed that production URL. `TELEMETRY_BASE_URL` can override the
profile default for a local build.

See [E2Engine CLI Privacy](PRIVACY.md) for telemetry details and the opt-out.

Build the binary used by the E2E test repository:

```bash
make build-cli-e2e
```

By default, this writes `bin/e2engine-e2e` with the E2E version and telemetry endpoint. Set `E2E_CLI_PATH` when the test checkout expects the binary at another path.

Build the `e2engine:local` Docker image for E2E tests:

```bash
make build-image-e2e
```

This uses the E2E version and the telemetry mock at `http://telemetry-http:9000`
inside the Docker network. Override `E2E_DOCKER_TELEMETRY_BASE_URL` if the mock
has a different network address.

## Development

Run tests:

```bash
make test
```

Run the linter:

```bash
make lint
```

Run race detection:

```bash
make test-race
```

Run the complete verification suite:

```bash
make verify
```

## Links

- [E2Engine website](https://e2engine.dev)
- [E2Engine documentation](https://e2engine.dev/docs)
- [E2Engine CLI documentation](https://e2engine.dev/docs/using-e2engine/cli/)
- [E2Engine on GitHub](https://github.com/e2engine)

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
