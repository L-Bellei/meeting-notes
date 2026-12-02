# GitHub Copilot model selection plan

## Status

Implementation complete; native desktop validation pending at the user's request.

## Plan

1. Add `copilot_model` with default `auto` and pass the saved model through the dynamic client into
   each Copilot SDK session.
2. Add an authenticated, consent-gated endpoint that lists available models without submitting a
   prompt; wire it in both API and desktop entry points.
3. Add a model selector to Copilot Settings with loading, error/retry, and unavailable-saved-model
   states.
4. Add focused Go and frontend tests for model listing, setting persistence, routing, and selection.
5. Review the diff, run targeted checks, and update continuation docs. Native desktop validation
   remains pending because the user chose not to close the running app.
