# Open work and release blockers

- Critical: actual Windows runtime smoke test; login expiry, connection, reconnect, order confirmation keyboard focus, actual account validation, full lifecycle and uncertain-result reconciliation.
- CI: full backend suite, actual packaged browser test (repair stale chargeBuy selector), static undefined-identifier lint, race/dependency checks, Windows runtime and branch protection. Build-only workflow does not satisfy all gates.
- Native UI: remove outer title bar; monitor/DPI-aware screen fit, sticky trading controls and all-SVG icons; native WebView2, window opacity/position recovery and sub-1 MB target remain unverified or pending.
- Technical intelligence: session VWAP for volume-bearing instruments, support/resistance, candle-close alerts, cooldown; no automatic trading.
- Broker data: external event-driven order updates (currently polling), exact after-charge settlement P&L, historical records before installation.
- CLI: verified automatic install/update completeness, supported version matrix, secure provenance.
- Personal signing: latest artifact unsigned. Separate signing utility not in this source baseline.
- Audit all previously requested features against imported code, including mini mode, shortcut coverage, single-instance enforcement, full trade book and per-section appearance. Do not claim coverage without source and tests.
