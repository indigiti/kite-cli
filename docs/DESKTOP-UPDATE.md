# Pro X Desktop refinement (2026-12-29)
Baseline: 82a34ae9948edf5b885ce896ae3df45aacb82055.

- Startup and manual monitor work-area fitting, with geometry tests (including negative monitor coordinates). Preserve fitting size if possible; do not change minimized/maximized windows. Random non-authentication window title isolates instance lookup. Actual Windows DPI and Edge title matching remain unverified. Continuous monitor-change recovery not implemented.
- Section ordering: drag-and-drop in Appearance, keyboard-accessible up/down, reset, validate and persist order. Reuse the original DOM ticket, chain, market depth and manager; no duplicate trading controls; adapt chain fit to section order.
- Embedded SVG action icons for major static and dynamic buttons. Existing text labels, order type and lot radio controls retained. No claim of exhaustive visual icon audit.
- Native WebView2 and removal of external Edge title bar are pending: the required dependency could not be downloaded in the offline build environment. This remains Edge-hosted. Do not mark those items complete.
- Existing broker execution backend unchanged. No real orders tested. 40/40 Node tests passed, Windows x64 compiled, geometry + existing Pro basket/charges and archive Go tests passed separately. Full Go suite timed out at 45s. Actual Windows/GUI/live validation and signing remain pending.
- REG-023: fit bounds must exclude taskbar, support negative coordinates, preserve fitting geometry, and target only the instance window; check Windows multi-monitor DPI, pin and close.
- REG-024: reorder settings-only; reject duplicate/unknown IDs, preserve ticket/selected contract/quantity, restore order, retain shortcuts and unresolved-order notices, no duplicate live order controls.
- REG-025: SVG controls preserve accessible action names and handlers, never render order prices as icons.
- EXE SHA-256: fc0be0eb34e5c39f0d771250f974a806da3de344d5a8dc88f1b8d7c4fa911746
- Source ZIP SHA-256: 6ae73f33f610d52b478c5671677ace0cef5ab8d63b35caa8960a8b6521467283
