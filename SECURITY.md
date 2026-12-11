# Security policy

## Supported versions

Pipal Root is pre-release. There are no supported versions yet.

## Reporting a vulnerability

A private reporting channel will be published before the first release. Until then, keep exploit details out of public issues.

## Trust model

Pipal Root assumes a single trusted operator. Root administers the host. Daily development and agents run under the developer account, which Pipal Root never grants sudo. `apply` trusts only an executable and configuration that unprivileged users cannot change. Inspection stays read-only, and optional services are private by default.

See the [security and trust model](docs/security.md) for the project rules.
