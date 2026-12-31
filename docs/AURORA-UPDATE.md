# Aurora appearance update — 2026-12-29
Baseline c22d8b94f73a84b9b28514dddd07e149769950f1.

- Three themes: Aurora Glass default, Precision Dark, AMOLED Black. Static gradients, glow and corner-radius preferences, independent of workspace, density presets and existing section arrangement.
- Sign-colored existing position P&L, ATM label and proportional five-level depth bars with one common bid/ask quantity scale. No fabricated data. Existing saved section arrangement retained; use Appearance to move order entry before depth.
- No backend changes. Existing shortcut/confirmation validation, depth fallback and pin integration retained in source. 48/48 Node tests passed; Windows x64 cross-compilation passed. No full backend rerun, Windows runtime or live account verification. EXE unsigned.
- REG-027: theme and density preferences must be independent; preserve explicit zero, normalize invalid values, preserve selected contract and order ticket, unique IDs, accessible controls and stale-price guards. No continuously animated gradients or backdrop filters. Verify actual Windows readability and narrow layouts before release.
- EXE SHA256: 17baa7842c32248e27512956c4189478a427e41e69d20a40071d3023ee948e49
- Source ZIP SHA256: 1ac10f3d7f62c38422591e7da28aff7196e783635d8cc7d48f41aab97674ddbd
- Prior native shell, title bar, CI and runtime gates remain pending.
