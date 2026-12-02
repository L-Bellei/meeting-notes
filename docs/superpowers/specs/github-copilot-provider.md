# GitHub Copilot provider

## Status

Plan approved; implementation is complete and validation is in progress.

## Goal

Add GitHub Copilot as an AI provider in Meeting Notes, using the signed-in user's Copilot subscription rather than a separate model API key. Keep Claude Code and Gemini available.

## Confirmed decisions

- Bundle the full Windows x64 Copilot CLI and open a visible console for the user to sign in.
- Pin the CLI release and verify the downloaded asset against its published SHA-256.
- The GitHub Copilot CLI License for `v1.0.107` permits redistribution of unmodified copies as part of an application with material functionality beyond the CLI. Meeting Notes must ship the license and retain applicable notices; its own license remains independent.
- Require the user to acknowledge before the first Copilot processing that meeting content is sent to GitHub and that individual-account terms allow inputs and outputs to be used for model development unless the user opts out in GitHub settings.
- Use the subscription's automatic model selection initially; do not add a separate API key field.
- Do not silently fall back to another provider.

## User experience

The settings screen offers Copilot alongside existing providers and explains that it uses cloud inference, the user's Copilot account, and the account's plan limits. A visible sign-in action opens the bundled CLI in a console. The user completes sign-in in that CLI; Meeting Notes does not read or display credentials.

Before enabling the first Copilot processing, the user must acknowledge the data-use disclosure in settings. Until acknowledged, backend generation must reject Copilot requests with an actionable error. The acknowledgment is persisted with the existing settings.

The explicit connection test sends one small prompt and may consume plan usage. Health/authentication status checks must not send a model prompt. Errors and plan/rate-limit failures are surfaced without a fallback.

## Processing and privacy

Use the official Go Copilot SDK with the bundled CLI. Meeting processing uses isolated, short-lived SDK sessions, automatic model selection, no agent tools, and cleanup in all completion paths. The implementation must avoid logging transcript text, prompts, model output, or authentication material. If cleanup fails, report it through the repository's normal logging without logging session content.

Meeting content is transmitted to GitHub Copilot for inference. GitHub's individual-account Terms of Service, Section J.3, state that inputs and outputs may be used for AI/ML development and improvement unless the user opts out in account settings. The UI must link to the current account settings and avoid claiming that the content is never retained or used for training.

## Distribution and licensing

The initial supported bundled asset is `copilot-win32-x64.zip` from Copilot CLI `v1.0.107` (124,113,166 bytes; SHA-256 `3056ce3acea5baeed0b61680df5296801dcd6d5e819dfe6ebdbd0ed385264430`). The build must preserve the CLI's extracted layout, include the matching upstream `LICENSE.md` and notices, and package the CLI only as part of Meeting Notes. Do not modify the CLI files.

The canonical Windows `build.ps1` path must acquire/verify the pinned asset and include it in both the installer and portable ZIP. Preflight must report a missing or invalid CLI bundle clearly; it must not produce an artifact that advertises Copilot without the CLI.

## Scope

In scope: provider selection and validation, settings persistence, Go SDK integration, CLI authentication launch/status, explicit connection test, API and desktop wiring, Windows bundle acquisition and packaging, focused tests, documentation, and native desktop validation.

Out of scope: macOS/Linux CLI packaging, custom model selection, use of enterprise/Microsoft 365 entitlements, automatic provider fallback, and changes to Claude or Gemini behavior.

## Acceptance criteria

- Copilot appears and persists as a provider without disturbing Claude/Gemini settings or their existing behavior.
- A user can sign in through the bundled CLI console, and the app can distinguish signed-in from signed-out state without sending a generation prompt.
- Copilot generation is blocked until the privacy acknowledgment is saved, including automatic processing paths.
- Each generation request uses no filesystem/shell/agent tools, avoids persisting meeting content in a reusable SDK session, and cleans up its session.
- Connection testing sends a bounded prompt; errors, rate limits, and timeouts are visible; there is no silent fallback.
- Both `cmd/api` and `cmd/desktop` wire the provider consistently.
- Targeted tests cover settings validation, provider routing, consent gating, error propagation, and cleanup.
- The canonical build verifies the pinned asset and license, and packages both the installer and portable ZIP with the Copilot CLI.
- The native desktop app is manually validated for provider selection, sign-in launch, consent gating, and a user-triggered connection test.
