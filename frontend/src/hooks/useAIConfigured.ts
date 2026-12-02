import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { api, getApiBase, useApiReady } from "./useApi"
import { useSettings } from "./useSettings"

interface AIHealth {
  configured: boolean
  valid?: boolean
  error?: string
}

export function useAIHealth() {
  return useQuery({
    queryKey: ["ai-health"],
    queryFn: () => api<AIHealth>("/api/ai/health"),
    staleTime: 5 * 60_000,
  })
}

export interface CopilotModelOption {
  id: string
  name: string
}

export function useCopilotModels(enabled: boolean) {
  const apiReady = useApiReady()
  return useQuery({
    queryKey: ["copilot-models"],
    queryFn: () => api<CopilotModelOption[]>("/api/ai/copilot/models"),
    enabled: apiReady && enabled,
    staleTime: 5 * 60_000,
  })
}

// useAIConfigured exposes whether the AI provider is usable.
// `configured` is derived locally from settings (instant, gates the UI).
// `valid` is optional provider-specific health; Gemini omits it to avoid a remote call.
export function useAIConfigured() {
  const { data: settings } = useSettings()
  const { data: health, isFetching } = useAIHealth()

  const provider = settings?.ai_provider || "claude-code"
  const model = settings?.gemini_model || "gemini-3.8-flash"
  const geminiModelConfigured = model === "gemini-3.8-flash"
    ? settings?.gemini_free_data_consent === "true"
    : settings?.gemini_paid_model_confirmed_for === model
  const configured = provider === "gemini-api"
    ? (settings?.gemini_api_key_configured ?? false) && geminiModelConfigured
    : provider === "github-copilot"
      ? settings?.copilot_data_consent === "true" && health?.valid === true
      : provider === "claude-code" && (settings?.claude_code_token_configured ?? false)

  return {
    configured,
    valid: health?.valid,
    checkError: health?.error,
    checking: isFetching,
  }
}

export function useClaudeLogin() {
  return useMutation({
    mutationFn: async () => {
      const res = await fetch(`${getApiBase()}/api/ai/claude-login`, { method: "POST" })
      if (!res.ok) {
        const body = await res.json().catch(() => ({ error: res.statusText }))
        if (res.status === 503) {
          throw new Error(
            "Claude Code não encontrado. Instale o Claude Code (npm i -g @anthropic-ai/claude-code) e tente novamente."
          )
        }
        throw new Error(body.error ?? "não foi possível abrir o login")
      }
      return (await res.json()) as { status: string }
    },
  })
}

export function useCopilotLogin() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async () => {
      const res = await fetch(`${getApiBase()}/api/ai/copilot-login`, { method: "POST" })
      if (!res.ok) {
        const body = await res.json().catch(() => ({ error: res.statusText }))
        throw new Error(body.error ?? "não foi possível abrir o login do GitHub Copilot")
      }
      return (await res.json()) as { status: string }
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["ai-health"] }),
  })
}

export function useAITest() {
  return useMutation({
    mutationFn: () => api<{ ok: boolean }>("/api/ai/test", { method: "POST" }),
  })
}
