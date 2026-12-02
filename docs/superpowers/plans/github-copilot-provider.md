# GitHub Copilot provider implementation plan

## Status

Approved by the user; implementation complete, validation pending.

## Plan

1. **Verify SDK and CLI contract**
   - Add the official Go SDK at a version compatible with Go 1.26.2.
   - Confirm the SDK accepts an explicit CLI path, exposes authentication status, supports disabling tools, and can delete sessions.
   - Confirm the pinned CLI archive layout and login behavior without installing it globally.

2. **Implement provider and backend tests**
   - Add Copilot to provider types, configuration validation, and `DynamicAIClient`.
   - Implement a small SDK adapter that uses the bundled executable, automatic model selection, no tools, bounded timeouts, and short-lived sessions with cleanup.
   - Add settings-backed consent gating and actionable errors; cover it at the shared generation boundary so manual and automatic processing cannot bypass it.
   - Add tests for routing, settings, consent, error propagation, and cleanup using fakes; do not make real Copilot requests in automated tests.

3. **Wire settings, authentication, and testing**
   - Add the provider selector and data-use disclosure/required acknowledgment to settings.
   - Add a visible-console sign-in action for the bundled CLI and a local authentication-status check.
   - Add explicit connection testing with one bounded prompt and clear usage/error messaging.
   - Wire shared behavior into both API and Wails desktop entry points; preserve existing providers.

4. **Package the licensed CLI**
   - Add a pinned version/checksum and a reproducible Windows fetch/verify step.
   - Preserve the upstream files unchanged; include the version-matched license and notices.
   - Integrate the bundle into `build.ps1`, installer, and portable ZIP; make preflight fail clearly when the bundle is missing or invalid.
   - Confirm the build does not overwrite unrelated working-tree changes.

5. **Review and validate**
   - Review the diff for privacy leaks, missing consent checks, inconsistent entry points, and accidental provider fallback.
   - Run focused Go and frontend tests plus static checks covering the changed surfaces.
   - Verify the CLI artifact checksum and license packaging; run canonical build checks only after confirming required local assets and tools are present.
   - Manually validate the native desktop flow; do not treat browser-only behavior as sufficient.

6. **Finish**
   - Update `.claude/STATE.md`, `.claude/DECISIONS.md`, `.claude/BACKLOG.md`, and `.claude/CHANGELOG.md` to reflect the completed feature and remaining limitations.
   - Report validation and any blocked packaging/manual checks. Do not commit unless explicitly requested.

## Confirmed external references

- [Copilot CLI License at v1.0.107](https://raw.githubusercontent.com/github/copilot-cli/v1.0.107/LICENSE.md)
- [Copilot CLI v1.0.107 release](https://github.com/github/copilot-cli/releases/tag/v1.0.107)
- [GitHub Terms of Service, Section J](https://docs.github.com/en/site-policy/github-terms/github-terms-of-service#j-ai-features-training-and-your-data)
- [Copilot Go SDK](https://github.com/github/copilot-sdk/tree/main/go)
