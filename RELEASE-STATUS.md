# Latest local release: KitePlus Pro SmartCompact
Date: 2026-12-29

## Artifact identity
- EXE: KitePlus-Pro-SmartCompact.exe
- SHA-256: 8e696d4b9b03c848410f82524368a62d0f5e4f6a0c4757911d9da7ab58288c59
- Editable source: KitePlus-Pro-SmartCompact-source.zip
- SHA-256: 981bba06c48d8588ded4d109d03c3f7c58692271984cce3fb4ef6964c27e2d9b
- These artifacts exist outside GitHub; this manifest is not a GitHub binary release or a source import.

## Cumulative changes since ConfirmationFix
- Pro: quick repricing, basket builder and sequential batch submission, bulk exit review and cleanup, eligible NRML linked GTT stop/target, local trade archive, P&L broker snapshot comparison, adaptive polling.
- Pro Clean: remove visible buy/sell charge-estimate buttons; keep backend estimate capability.
- KeepAwake: pin-linked Windows display/sleep prevention, release when unpinned or closed, embedded SVG header icons.
- SmartCompact: left-aligned 1/2/5/10 lot presets, centered editable whole-number lots, right-aligned MIS/NRML and LMT/MKT/SL radios, conditional price and trigger inputs, wrap on narrow windows. Retain existing execution and Enter/Esc confirmation.

## Evidence and pending gates
The archived SMART-COMPACT-TESTS.txt records 29/29 JavaScript tests passed. The local Windows x64 artifact exists. This manifest does not certify Windows runtime, live execution, or a fresh backend test run. The executable is unsigned.
Pending: complete source import, CI and branch protection, native single title bar and monitor-aware Smart Screen Fit, full SVG conversion, VWAP/support-resistance alerts, external event-driven order updates, exact settlement P&L, automatic CLI installation completeness, native WebView2, signing and live Windows validation.
Do not drop any cumulative requirement in AGENTS.md. Do not build from a stale source archive. Import and audit the exact source identified above before establishing a release branch. Future changes must be committed and checked by CI before distribution.
