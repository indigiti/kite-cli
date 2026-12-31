# Application and engineering flow

## Startup and account
Launch -> local backend readiness -> existing official CLI discovery -> verify user profile -> interactive login and 2FA if expired -> load catalogue, account and chain -> subscribe to relevant ticks. If CLI is missing, show actionable setup status; fully automatic installation is a requirement but not included in current baseline. No hardcoded live data.

## Instrument selection
NSE/BSE filter -> available index/stock options -> expiry -> ATM range -> exchange-qualified catalogue and spot quote -> CE/PE selection -> selected-leg depth and lot/tick metadata. Preserve exact selected instrument across ticks; discard stale responses.

## Order ticket
Left presets 1/2/5/10 -> centre editable positive whole lots -> right MIS/NRML and LMT/MKT/SL -> clickable valid Bid/LTP/Ask or manual price -> BUY/SELL -> broker-prepared compact review (exact account, contract, side, product, type, qty, price and trigger) -> Enter or explicit confirm -> serialized CLI write -> broker ID/status -> refresh order book, positions and margin. Esc cancels. Expired/replayed token, stale or invalid prices and uncertain submissions block execution. Never treat acknowledgement as fill or automatically retry an unknown write.

## Order and risk management
Combined view groups by exact exchange, instrument, expiry and product. Pending buy/sell, signed net, uncovered and P&L are separate. Modify/cancel/reprice only eligible pending orders. Individual exit and bulk exit require fresh broker state and confirmed review. Bulk exit first reviews conflicting pending options/GTT cleanup, verifies it, then prepares fresh position closures; sequential orders stop on uncertainty or residual positions. Basket execution is sequential, not atomic. Eligible NRML linked GTT stop/target is not ordinary MIS protection and can persist when app closes. No automatic reversal.

## Market data and P&L
Persistent tick stream where supported -> selected depth and relevant positions -> coalesced incremental rendering -> estimated streamed P&L / realised-unrealised -> compare last broker snapshot and day MTM. Order updates use adaptive polling (approximately 3s pending, 8s otherwise); not external event streaming. Capture daily trade history locally; actual settlement and past-date import are pending.

## Window
Single internal header, pin-linked Keep Awake, appearance preferences, scrollable chain and compact ticket. Existing outer Edge title bar, monitor-aware screen fit, full SVG conversion, native WebView2 and technical alerts remain pending. Closing the app never cancels broker orders or closes positions.

## Development
Read AGENTS and release status -> branch from current main -> implement cumulative change -> run mock Go tests and JS tests -> verify embedded modules and Windows build -> exercise packaged UI and Windows runtime -> review PR -> merge only after required gates -> publish versioned source + EXE + checksum + test evidence + rollback reference. No real account orders in automation; no credentials in repository. Actual account verification is separate from CI.
