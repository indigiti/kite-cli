# Latest local release: KitePlus Pro SmartCompact
Date: 2026-12-29

## Artifact identity
- EXE: KitePlus-Pro-SmartCompact.exe
- SHA-256: 8e696d4b9b03c848410f82524368a62d0f5e4f6a0c4757911d9da7ab58288c59
- Editable source: KitePlus-Pro-SmartCompact-source.zip
- SHA-256: 981bba06c48d8588ded4d109d03c3f7c58692271984cce3fb4ef6964c27e2d9b
- All 30 archive files imported unchanged under app/. Git blob hashes compared with original bytes: 30/30 matched. The EXE is not uploaded as a GitHub release.

## Evidence
Archived SMART-COMPACT-TESTS.txt: 29/29 JavaScript tests. Previous local Windows x64 compilation. This import is not a new executable or a new live account test. The executable is unsigned. Browser test was blocked previously and contains a stale removed charge button selector. Full Windows runtime, fresh backend and GUI release gates remain pending until verified. See docs/PENDING.md and docs/REGRESSION-REGISTER.md.

## Baseline
Keep AGENTS.md as the permanent cumulative requirements. See CHANGELOG.md for build history and docs/FLOW.md for exact workflow. The current shell is Edge plus localhost, not native WebView2. Missing-CLI auto installer not included in current baseline. Never use stale ZIPs for future changes.
