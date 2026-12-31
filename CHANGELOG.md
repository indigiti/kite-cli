# Cumulative change history — 2026-12-29

This history records the successive local builds. "Implemented" means source or previous build evidence; it does not imply Windows/runtime/live-account verification. All 30 files of the latest SmartCompact source archive have been imported unchanged under app/.

| Build / phase | Change | Remaining limitation |
|---|---|---|
| Desktop / Portable | Initial UI and paper prototypes | Superseded; not release baseline |
| Live Preview | Official CLI, live-only interface | Initial execution read-only |
| StartupFix | Backend readiness, independent lifecycle, logs | Windows runtime gate |
| AutoSetup / AuthFix | Session verification, interactive console login, error reporting | Automatic missing-CLI installation not present in latest baseline |
| MarketDepth | Selected CE/PE five-level bid/ask depth | Live data availability depends on broker |
| Appearance | Section-specific fonts, weights, rows, presets, saved preferences | Actual DPI/layout test pending |
| Instruments / CatalogueFix | Dynamic index/stock picker, NSE/BSE filters, expiries, wrapped catalogue parsing | Live catalogue compatibility test pending |
| ExchangeFix | Exchange-qualified NFO/BFO instruments and spot mapping | No cross-exchange fallback |
| Compact | ATM range-dependent chain height, connection dot, close icon | Native screen fitting pending |
| Lite | Reduced Go binary overhead, stripped symbols | Sub-1 MB target not achieved |
| Personal Setup | Local self-signed certificate workflow (separate utility) | Latest EXE unsigned; utility source not included |
| PnL Refresh / LiveStream | Independent P&L, tick streams, incremental UI, real order bridge, reconcile | Exact settlement P&L and external order-event streaming pending |
| QuickConfirm | Compact order review, Enter/Esc, single-use confirmation | GUI test pending |
| SessionFix / ConfirmationFix | Interactive reauth; restored summarizeRequest import; corrected empty book and invalid bid/ask | GUI test pending |
| Pro | Reprice, baskets, bulk exit review/cleanup, eligible NRML GTT, trade archive, adaptive order polling, P&L comparison | Sequential batch, no atomic execution; settlement and live tests pending |
| Pro Clean | Removed visible buy/sell charge controls; retained underlying capability | Do not reintroduce without approval |
| KeepAwake | SVG header, native power request tied to pin, release on unpin/window close | Windows power/runtime test pending |
| SmartCompact | Left lot presets, centre editable lots, right product/type radio controls, validation, conditional price/trigger | Narrow windows wrap; outer title bar remains |
| Repository import | Byte-exact 30-file baseline under app/, documented flow and regression history | No new trading code or EXE in this import |

Do not infer earlier features are retained just because they appeared in a release note. Audit the actual source and report gaps before each release. New fixes must be cumulative.
