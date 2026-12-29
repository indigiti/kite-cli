# KitePlus Pro — cumulative Windows x64 release candidate

Based on the last available editable ConfirmationFix source package, not a recovered binary. Preserves the Go backend, embedded HTML/CSS/JS, official CLI session flow, catalogue, market streaming, depth, appearance settings and QuickConfirm. Uses installed Microsoft Edge and official Kite CLI. No simulated data or test CLI is embedded in the executable. The executable is unsigned and Windows runtime/live broker execution are not verified; do not rely on this candidate for time-critical real-money transactions until checked on your computer. No actual orders were sent during tests.

## Run
Close prior KitePlus windows; double-click `KitePlus-Pro-Clean.exe`. The existing Zerodha CLI must be installed. Sign in via the official CLI console and complete 2FA if required. Verify actual orders and positions directly with Kite. The application stores preferences and audit records under `%LOCALAPPDATA%\KitePlus`.

## New functionality and scope
- **Quick repricing:** Orders tab ↔ opens Bid, LTP, Ask selection for an OPEN regular limit order. The chosen quote is captured, not chased automatically; review total quantity and new limit price before confirmation. Existing order status and tick size are rechecked. Other editable types use ordinary modification.
- **Basket:** Standalone charge-estimate buttons and their UI handlers removed at user request. Backend estimate capability retained. Basket button stages up to 20 option legs, calculates combined margin, and prepares a single explicit review of every leg. Execution is sequential, never atomic; stop on rejected, uncertain or unverified responses. Do not resubmit whole basket after a partial outcome. Review actual broker book.
- **Exit review:** two separately confirmed phases. First review pending option-order cancellations and active derivative GTT deletions; verify outcomes, then prepare square off all against fresh positions. All pending derivative orders and active derivative GTTs must be clear, including pending entries on flat contracts. Unsupported contracts/products/varieties or >20 legs block the batch; use official Kite for remaining cases. Bulk closing is protected-market order submission and stops if a leg is not fully filled or a residual position remains. It does not guarantee all positions close. No automatic retries, reversal, or silent cancellation.
- **Linked SL / target:** create and delete broker-native two-leg GTT on eligible NRML option net positions only (not MIS); validate full current lot quantity, trigger/limit prices, current price and no conflicting orders or existing triggers. A broker GTT persists after closing the app and may trigger even if a position is changed elsewhere; cancel it before modifying/closing positions. A trigger is not a fill. GTT edit is delete/recreate with separate reviews, not atomic in-place modification. Broker eligibility remains authoritative.
- **P&L:** click Position P&L to compare the exact last broker-reported position P&L / day MTM with streamed estimates and timestamp. Realised/unrealised broker split is shown only if consistent; local split remains an estimate. Does not reconcile actual contract-note charges or settlement ledger.
- **Trade archive:** capture today's executed fills from official CLI periodically (about every 2 minutes while connected) and store local account-separated daily snapshots under `trade-history`. Only dates captured by this application are available; historical Console import not implemented. User data stays local.
- **Order reconciliation:** immediate refresh after local execution; adaptive deduplicated polling about 3 seconds while pending orders exist and 8 seconds otherwise, subject to request latency/backoff. Positions refresh on detected changes. This is not external WebSocket order-event streaming: the documented official `stream ticks` CLI command exposes market ticks, not a separate order update feed.
- **Native WebView2:** pending. Current Edge app window retained to avoid untested shell regression.

## Safety and known limitations
Explicit per-request or batch review with Enter / Esc, expiring single-use token, serialized writes, exact contract/account and lot/tick checks, persistent uncertain-outcome lock and audit log. Batch review never promises exchange acceptance or a fill; partial batch outcomes require manual reconciliation. Do not clear review locks without examining actual orders, positions and GTTs. Existing session and appearance settings retained in source; automatic missing CLI installer is not included in this baseline. No code signing or public certification. Windows runtime, live API compatibility, UI browser functional test and real-account validation are release blockers. Browser smoke test was attempted but navigation to local test server was blocked by environment administrator policy.

## Build and tests
Go 1.23.2 in current environment; upgrade to a supported security-patched toolchain for production. On Linux:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o KitePlus-Pro-Clean.exe .
go test -v -timeout 120s ./...
node --test tests/*.test.mjs
node --check ui/app.mjs
```

All Go integration tests use the isolated Python mock CLI, never a live broker. Unix fixture requires Python 3; use system Python to avoid excessive startup overhead. Test files are excluded from the embedded UI. Browser test requires Playwright and Chromium, and a locally built Linux binary `/tmp/kiteplus-live-test`; it must be run in an environment that permits loopback navigation. See `TEST-RESULTS.txt` for actual run results. GitHub application source import and mandatory CI/Windows gate enforcement remain pending.

## Smart Compact update
Preserves KeepAwake backend. Adds single-row preset/quantity/product/type controls; hidden selects preserve existing broker bindings. Narrow windows wrap. Windows runtime not tested. Outer title bar unchanged.

## Keyboard update
B/S opens the existing BUY/SELL confirmation, Enter confirms and Esc cancels. 1/2/5/0 sets lot presets, +/- adjusts lots, F2/F3 focuses price/lots, Ctrl+P toggles pin, Ctrl+R refreshes. No shortcuts while typing, another dialog is open, the document is hidden or unfocused, or a key repeats. Enable/disable in Appearance; stored with appearance settings. No global shortcuts or direct order submission. Custom remapping and selected-order shortcuts are not included. Windows GUI/live validation remains pending.

## Pro X workspace redesign (phase 1)
Compact (default), Full Pro and Mini are selectable in the header and persisted in appearance settings. The order ticket stays above market depth and retains all existing execution handlers, lot presets, B/S review and Enter/Esc confirmation. Compact offers optional depth via the layers icon; Full Pro shows depth; Mini hides chain and trade manager, with an explicit notice. Switch to Compact/Full to change contract or manage orders. Connection and unresolved-order notices remain accessible. Native window title lookup now matches the Pro X HTML title; Windows pin/close behavior needs runtime verification. The outer Edge title bar remains. No new broker functionality, native WebView2, true monitor-aware fit, global shortcuts, technical alerts or arbitrary section reordering in this phase. Browser smoke is blocked by the environment's localhost navigation restriction; full backend tests timed out. This is an unsigned Windows release candidate, not a live-certified release.


## Pro X Desktop refinement (Edge-hosted)

- Screen Fit: the Windows host clamps the window to its current monitor work area on startup, and via the header fit icon. Existing size is preserved if it fits; minimized/maximized windows are left alone. A random, non-authentication instance title targets the correct trading window. Windows DPI behaviour and Edge title matching still require actual Windows verification.
- Appearance > Section arrangement: drag option chain, order entry, market depth and orders/positions; or use the up/down buttons. Order is validated and saved, with a reset. Live trading controls themselves are not draggable.
- Embedded SVG action controls replace the main static and dynamic glyph buttons; text labels and existing radio/quantity controls remain.
- Go/CLI trading logic is unchanged; order confirmation and keyboard behaviour are retained.
- Native WebView2 and removal of the external Edge title bar are NOT implemented in this build. The dependency download failed (DNS/network access unavailable). No unsupported frame manipulation is used.
- Validation: 40/40 Node tests, Windows x64 cross-compilation, monitor geometry test, and the Pro charge/basket and archive tests passed. Full Go suite timed out at 45s; actual Windows runtime, GUI and live-account checks remain open. Unsigned release candidate.

## Pro X DepthFix
- Smart Compact and Full display selected-contract depth automatically; older compactDepth=false preferences no longer hide the section. The layers button collapses/expands depth, or switches Mini back to Compact.
- Re-enabled selected-contract broker snapshot fallback when live depth is absent or no longer updating. No simulated depth. Existing stale and contract identity guards retained; live depth age tracks actual tick arrival, not repaint time.
- Broker depth failure is displayed explicitly. No broker write logic changed.
- 44 Node tests and Windows x64 cross-compilation passed; actual Windows and live broker depth still need verification.

## Aurora appearance update
Appearance offers Aurora Glass (default), Precision Dark and AMOLED Black. Gradient intensity, ambient glow and radius are saved independently of existing density presets and workspace settings. Static opaque CSS gradients avoid backdrop blur. Depth quantities use a shared five-level scale. Existing saved section arrangement is retained; order entry, shortcuts and backend validation are unchanged. Position P&L sign colors use the existing broker/estimated values, not a new calculation. Windows x64 cross-compilation and 48 JavaScript tests passed; actual GUI/live trading validation is not included. Native WebView2 and external title bar removal remain pending.

### SVG header update
All header actions use embedded SVG icons, including the current workspace selector and connection indicator. Click the blue workspace icon to select Full Pro, Compact or Mini Scalper in an accessible modal. Branding remains visible; tooltips and keyboard focus are retained. Existing workspace preferences, pin and trading shortcuts are unchanged. 51 JavaScript tests passed and Windows x64 cross-compile succeeded; actual Windows runtime and full backend tests not rerun.
