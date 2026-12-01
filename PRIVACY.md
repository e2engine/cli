# E2Engine CLI Privacy

E2Engine CLI works with E2Engine data stored locally, by default in the current
OS user profile. It does not send CLI arguments, spec contents, or E2Engine
project data as telemetry.

Telemetry is enabled by default in release builds. It records operational
metadata such as the operation and outcome, duration, error category and code,
operating system, architecture, product version, and random event and session
identifiers. It does not include raw error messages, stack traces, file paths,
project identifiers, CLI arguments, or arbitrary diagnostic payloads.

Set `E2ENGINE_TELEMETRY_DISABLED=1` (or `true`) in the CLI environment to disable
telemetry before running a command. When disabled, E2Engine CLI does not
register a telemetry installation, read telemetry credentials, collect events,
or make telemetry network requests. Existing telemetry credentials are not
deleted.

Report privacy questions or suspected data-handling defects through the
[E2Engine CLI issue tracker](https://github.com/e2engine/cli/issues).
