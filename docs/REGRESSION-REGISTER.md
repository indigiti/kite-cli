# Regression register

| ID | Historical defect / requirement | Required regression protection |
|---|---|---|
| REG-001 | 127.0.0.1 refused connection | Backend readiness before UI; startup and shutdown smoke test |
| REG-002 | Official CLI missing | Detect missing dependency and offer verified installation; automatic installation remains pending |
| REG-003 | Expired session / sign-in incomplete | Interactive console stdin/stdout/stderr, profile verification, correct status and diagnostics |
| REG-004 | JSON cannot unmarshal object into []instrument | Catalogue wrapped/array fixtures and verified fallback; do not show fabricated symbols |
| REG-005 | Different exchange blocked chain | Spot NSE/BSE vs derivatives NFO/BFO; exact catalogue and quote matching |
| REG-006 | ATM ±10 only showed seven rows | 2n+1 auto-height subject to screen; fixed mode explicit; preserve scroll |
| REG-007 | Frozen P&L | Independent refresh; streamed price calculation, stale and broker comparison tests |
| REG-008 | Raw JSON confirmation | Human-readable reviewed order fields; no raw payload in normal ticket |
| REG-009 | summarizeRequest undefined | Import/module checks and packaged BUY/SELL interaction |
| REG-010 | SessionFix dropped QuickConfirm | Run complete cumulative suite, not just feature-local tests |
| REG-011 | Connected empty book said Not connected | Distinguish empty data vs unavailable vs disconnected |
| REG-012 | Bid/Ask 0.00 selectable | Invalid/missing/stale quote not selectable |
| REG-013 | Duplicate live order | Single-use expiring confirmation, repeat Enter protection, unknown-outcome lock |
| REG-014 | Preferences lost | Upgrade and save/load tests; keep account and appearance state |
| REG-015 | Charge-estimate buttons clutter | No standalone charge UI; preserve backend capability |
| REG-016 | Pin/sleep issue | Native pin-linked power request released on unpin and close; actual Windows test |
| REG-017 | Ticket alignment and lots | Presets left, editable positive whole lots centre, product/type right; responsive wrap and correct broker bindings |
| REG-018 | Exit/target reversal hazard | Mock partial fill, conflict, GTT, timeout and sequential batch cases; broker state authoritative |
| REG-019 | External title bar and off-screen window | Pending native monitor/DPI-aware fix, never mark complete without Windows test |
| REG-020 | Stale browser smoke test | Existing app/tests/browser_smoke.py still clicks removed chargeBuy control; repair fixture before treating GUI test as a gate passed |

Evidence: archived app/SMART-COMPACT-TESTS.txt records 29 JavaScript tests; app/TEST-RESULTS.txt records an earlier 27-test run. Prior Pro mock-backend results do not establish a fresh SmartCompact run. Windows fixture skips Unix Python-shebang integration tests; Linux mock suite is required. Browser smoke not validated. Tests and source import are not live-account verification.
