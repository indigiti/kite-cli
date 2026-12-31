# Pro X DepthFix — 2026-12-29
Baseline b044bc8cb888ef16c7ab86063c826183fc86d8f2.

- Compact and Full show selected-contract depth even with legacy compactDepth=false; the layers icon collapses/expands, or switches Mini to Compact.
- Re-enabled selected-contract snapshot fallback when live depth is unavailable. Single in-flight request, instrument/generation guard, no fallback in Mini, stale data controls disabled. No fabricated depth or trading-backend changes.
- Live age tracks received tick timestamp rather than repaint time. Broker depth error reported explicitly.
- REG-026: selecting CE/PE displays depth in Compact and Full; preserve collapse control, restore on selection, allow Mini escape, reject stale/other-contract response, snapshot fallback without overwriting fresher depth.
- 44/44 Node tests passed; Windows x64 cross-compilation passed. Windows GUI and live broker depth are unverified. Full backend suite not rerun in this change. Unsigned EXE; previous desktop limitations remain.
- EXE SHA256: 74849dcc899d7ec752d5c0115527ac7f803081975e3faa96a2b6732487d7b169
- Source ZIP SHA256: bacdd4bcc3418936b6818df5895189f97fef1bb9374e3aa9439a6c37c064719d
