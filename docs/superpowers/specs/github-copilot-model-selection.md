# GitHub Copilot model selection

## Status

Implementation complete; native desktop validation pending at the user's request.

## Goal

Let users choose which GitHub Copilot model Meeting Notes uses while keeping Copilot as the
selected provider. Claude Code and Gemini model selection remain unchanged.

## Confirmed decisions

- Load model options from the authenticated Copilot account through the official SDK; do not
  maintain a static catalog.
- Keep `Auto` as the default and persist the selection in the existing local settings store.
- Use the selected model for summaries, key points, tasks, and the explicit connection test.
- Querying the model catalog requires saved Copilot consent and a signed-in user, but does not
  submit meeting content or a model prompt.
- If a previously saved model is not returned by the current catalog, preserve it in the selector
  rather than silently changing the user's setting.
- Do not silently fall back to `Auto` or another provider when a chosen model fails.

## Scope

In scope: a `copilot_model` setting, default migration, authenticated model-list endpoint, model
selector and loading/error states in Settings, passing the selected model into Copilot sessions,
and focused backend/frontend tests.

Out of scope: changes to Claude Code or Gemini, manual model-ID entry, automatic provider
fallback, or sending meeting content while loading the model catalog.

## Acceptance criteria

- New and existing installations default to `Auto`.
- The settings UI shows the account's available models after the saved Copilot provider and consent
  are confirmed and authentication is valid.
- Selecting a model persists it and the same model is used for every Copilot generation path.
- Catalog errors are visible and retryable; an unavailable saved model is not silently discarded.
- Both `cmd/api` and `cmd/desktop` expose the same catalog behavior.
- Tests cover consent/auth gates, model mapping, persistence, generation routing, and UI selection.
