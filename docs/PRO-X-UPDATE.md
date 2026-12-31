# Pro X — phase 1 (2026-12-29)

Baseline: keyboard commit 01135be414f3a112bf20f768504da5d791030fce.

- Three persistent workspaces: Compact default, Full Pro, Mini. Compact depth optional, Full depth shown, Mini hides chain and manager with explicit notice. No duplicate order ticket.
- New dark palette and compact spacing; depth moved below order controls; sticky ticket where viewport permits. Native title lookup updated to match page title.
- No execution logic change. Existing B/S review, lot validation, Enter/Esc and pin-linked Keep Awake retained. Windows runtime not verified.
- 35/35 JS tests passed; Windows x64 cross-compile succeeded. Go integration tests timed out; browser smoke blocked by ERR_BLOCKED_BY_ADMINISTRATOR on localhost. Neither suite is marked passed. No live orders tested. Unsigned release candidate.
- Pending: outer Edge title bar removal/native WebView2, native monitor-aware fit, arbitrary section rearrangement, remaining SVG conversion, technical alerts, keyboard remapping and navigation, CI and prior gates.
- Regression REG-022: switch modes without duplicating trade controls or clearing selected instrument/quantity; preserve keyboard enablement, appearance settings, connection and unresolved-order notices. Test actual Windows layout and pin/close in every mode.

EXE SHA256: a89efcadbf24fc739209ddd88eb96495f2c5a8062d5f503bc2be91ad17eb55fc
Source ZIP SHA256: 88949c79ceff7f226133040a48ee73898abe7dd45790bb792ef179ca01b8710c
