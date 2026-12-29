# Keyboard update — 2026-12-29
Baseline: SmartCompact import commit 339e356d1270724e3fe95354c171d2fd77e65751. No backend trading code changes.

- B/S opens existing BUY/SELL confirmation; Enter/Esc retained.
- 1/2/5/0 lot presets, +/- lot adjustment, F2/F3 price/lots focus, Ctrl+P pin and Ctrl+R refresh.
- Shortcuts blocked on repeated/composing events, editable fields, unfocused/hidden document, modal dialogs and disabled controls. Enable/disable saved via appearance preferences. No global shortcuts.
- Fixed stale browser smoke selector for removed charge buttons and added keyboard review steps to that test. Browser test not run.
- 33/33 JavaScript tests passed; Windows x64 cross-compile succeeded. No fresh full backend, GUI or live account test. EXE unsigned.
- Custom key remapping, arrow navigation and selected-order modify/cancel/exit shortcuts remain pending. Do not claim them complete.
- Native WebView2, screen fitting, outer title bar removal, full SVG conversion, VWAP/support/resistance/alerts and all previous pending requirements remain open.
- EXE SHA256: 81ffa2ee0056212779a2c5f70b909afdcb1d3fdbc2b07d071927cc25c7160437
- Source ZIP SHA256: 05e16b29f490f47b86c6331e8cc1b2647bf1f3c8bf0d8fb7f5c33a09c53736a0
- Regression REG-021: no B/S while typing or other dialogs open; no repeated key or disabled-button execution; reuse existing explicit confirmation. Keep this regression for all future builds.
