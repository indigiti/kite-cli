# KitePlus — permanent development instructions

## Project identity
Personal Windows floating trading terminal for Zerodha, using official upstream https://github.com/zerodha/kite-cli. This repository is the application source of truth, not an official Zerodha product. Preserve the existing Go backend and embedded HTML/CSS/JS interface unless an explicitly approved migration preserves all capabilities. Never reconstruct a release from an old executable or stale source tree when current source exists.

## Mandatory feature baseline
- Portable Windows x64 EXE, double-click launch, minimal user interaction; automatic official CLI detection/install with provenance and integrity verification, reuse existing session, interactive login/2FA on expiry, actionable errors, no credentials in logs.
- Compact dark draggable always-on-top window, mini mode, connection dot with tooltip, refresh/settings/close icons, borderless secondary icons at 50% opacity and full on hover. Closing application must not cancel orders or close positions. Clean backend shutdown.
- Searchable instrument catalogue: indices first, stocks second, NSE/NFO and BSE/BFO filters, favourites/recent, actual available expiries, nearest default, NIFTY default, ATM ±2 default, automatic chain loading. No hardcoded live catalogue or lot sizes.
- ATM range and automatic height (2n+1 rows when space permits), fixed and fit-screen modes, sticky headers, internal scrolling, preserve selection and scroll, automatic ATM centring on initial load.
- Per-section font sizes, row heights, weights, visible rows, trade manager height, presets, saved preferences and reset.
- Live underlying and option prices; clicking CE/PE selects exact contract and opens collapsible five-level exchange depth with bid/ask, quantities, order counts, spread, visible imbalance, selectable limit prices. No zero or fabricated quotes; stale/disconnected indication.
- Persistent streaming where supported, independent account reconciliation, coalesced incremental rendering, tick-driven position P&L, clearly labelled estimated realised/unrealised and day MTM, available margin.
- Quick lot presets 1/2/5/10 and custom quantity, MIS/NRML where supported, order type/price selection, current lot/tick size validation.
- Real-money BUY/SELL, modify/cancel pending orders, individual partial/full square off. No paper trading or placeholder live data. Explicit compact confirmation showing exact symbol/expiry/exchange/side/product/type/quantity/price/trigger as applicable. Enter confirms only active focused dialog; Esc cancels; no repeated-key submission, single-use expiring token, no raw JSON in normal UI.
- Full broker order book including external Kite orders, statuses, partial fills and rejection reasons; combined and positions tabs, single-line rows, expandable details, icon actions. Group by exact exchange/instrument/expiry/product; pending buy/sell, signed net quantity, uncovered exit quantity, P&L. Never double-count linked exits. Executed orders cannot be deleted.
- Broker is authoritative. Validate account and contract, protect against duplicate submission and stale data, persist audit log and uncertain-order lock; never blindly retry writes. Distinguish acknowledgement, fill, rejection and cancellation. Reconcile before exit; do not reverse unintentionally. No live trades in automated tests.

## Regression cases — never drop
1. Localhost readiness before launching UI; keep backend alive independently of Edge launcher; actionable startup log.
2. Missing CLI automatic setup; expired login must launch interactive console with stdin/stdout/stderr connected and verify profile afterwards.
3. Catalogue JSON object/array mismatch (cannot unmarshal object into []main.instrument); handle verified envelopes and export fallback.
4. NSE/BSE spot vs NFO/BFO derivative mapping; exact exchange-qualified identifiers; do not weaken validation.
5. Chain height follows ATM selection, no fixed seven-row cap in auto mode.
6. P&L independent of failed margin/order requests; refresh from streamed position prices, distinguish stale/closed market.
7. QuickConfirm helper summarizeRequest and its import must be included in actual packaged assets; exercise BUY/SELL confirmation in browser runtime, not syntax check alone.
8. Connected empty order book must not say Not connected; zero bid/ask is unavailable and cannot populate price.
9. SessionFix must retain QuickConfirm and all preceding features; fixes must be cumulative.
10. Preserve user settings, login session and catalogue across upgrades; avoid duplicate application instances.

## Development and release rules
- Read this file, feature baseline, latest release manifest, changelog and open issues before coding. Compare against last known release commit; branch from current main, never from arbitrary old ZIP.
- Every PR identifies affected features and regression tests, updates status/changelog and lists intentionally deferred changes. No feature removals without explicit user approval.
- Require Go unit/integration tests with mock CLI, JS lint/static checks including undefined identifiers, browser functional tests of packaged assets, Windows x64 compilation and Windows runtime smoke tests. Test expiry, partial fills, timeout, reconnection, double-click/Enter, short/long exits, external orders and malformed responses. Never send real orders from CI.
- Build release from immutable commit; archive editable source, test results, versioned EXE, SHA-256, CLI compatibility version and commit SHA. Verify embedded assets/imports in final binary. Publish previous known-good artifact for rollback.
- Separate implemented, mock-tested, Windows-tested and live-account-verified status. A timeout/skipped test is not a pass. Do not claim signed/certified unless verified. Personal signing must be local with consent; do not disable Defender or SmartScreen.
- Prioritise correctness, responsiveness and stability over binary size. No architecture change or compression solely to hit size target.

## Outstanding / not verified
Latest conversation build: ConfirmationFix, following LiveStream, QuickConfirm and SessionFix. Source and binary must be imported and checked before treating any feature as verified. Actual Windows runtime, full backend suite, authenticated live order lifecycle and reconnect behaviour remain unverified. Emergency exit all, linked SL/target, event-driven order updates, full trade history/charges, exact P&L reconciliation, automatic CLI installation completeness, native WebView2 migration, sub-1 MB target and signing are pending or require verification. Full order/trade book, mini mode, shortcuts and all prior UI features must be audited against actual source rather than assumed complete.
