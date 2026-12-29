# SVG header update — 2026-12-29
Baseline: 344a71d5044c90a3546335b5a53b293d6bffe50e (Aurora).
- Replaced workspace dropdown with embedded SVG icon, updated to match Full Pro, Compact or Mini Scalper. Modal choices retain accessible names and visible labels inside the dialog, with focus returned to toolbar on close. Existing modal shortcut guards prevent order shortcuts during selection.
- Connection status uses SVG with existing status colors, retained title and ARIA status. All toolbar action buttons are borderless 16px SVG, 50% inactive opacity, 100% hover/focus, active pin and workspace highlights. Branding retained.
- Existing workspace persistence, direct mini toggle, all other toolbar IDs, trading backend, themes, depth and appearance settings retained. Updated browser smoke selector. REG-028: no visible action labels/select in header; all buttons accessible; workspace switching retains existing behavior; modal prevents trading shortcuts.
- 51/51 Node tests passed. Windows x64 cross-compile and ZIP integrity check passed. Actual Windows GUI and full Go/live broker tests not rerun. Unsigned executable; native WebView2 and outer title bar still pending.
- EXE SHA256: 3947f55911311a322ba27e3f5a15b4227d9f4ba6dca380ddf9c93576c3c610f7
- Source ZIP SHA256: 7de901e1252935cbc3521cb921610dc4979bacd55b8328894769c5ba2281bd43
