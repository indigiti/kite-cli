# KitePlus — Windows floating trading terminal

Personal application using the official [Zerodha Kite CLI](https://github.com/zerodha/kite-cli). This is not the official CLI repository and has no broker endorsement.

## Source of truth
- [AGENTS.md](AGENTS.md): mandatory cumulative requirements and release rules.
- [Application source](app/): exact SmartCompact source archive import (30 files, verified Git blob hashes).
- [Release status](RELEASE-STATUS.md): current build identity, evidence and blockers.
- [Change history](CHANGELOG.md) and [regression register](docs/REGRESSION-REGISTER.md).
- [Trading and development flow](docs/FLOW.md).
- [Application build instructions](app/README.md).

Run/build from app/. Automated tests must use the isolated mock CLI. The existing local EXE is an unsigned release candidate; Windows runtime and actual broker order execution are not certified by source import or CI compilation.

The project uses Go and embedded HTML/CSS/JS with Edge, not native WebView2. No actual orders are placed in CI. Keep credentials, account history, audit logs and private signing keys out of this public repository.
