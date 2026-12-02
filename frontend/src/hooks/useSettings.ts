import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { api, useApiReady } from "./useApi"

export interface Settings {
  user_name: string
  ai_provider: string
  claude_code_token_configured: boolean
  claude_code_model: string
  gemini_api_key_configured: boolean
  gemini_model: string
  gemini_free_data_consent: string
  gemini_paid_model_confirmed_for: string
  copilot_data_consent: string
  copilot_model: string
  auto_generate: string
  whisper_language: string
  whisper_model: string
  whisper_device: string
  keep_audio: string
  recording_hotkey: string
  meeting_name_template: string
  sidebar_pinned: string
}

export type SettingsForm = Partial<Settings & { claude_code_token: string; gemini_api_key: string }>

type WritableSetting = Exclude<keyof Settings, "claude_code_token_configured" | "gemini_api_key_configured"> |
  "claude_code_token" | "gemini_api_key"
export type SettingsUpdate = Partial<Record<WritableSetting, string>>

export const WRITABLE_SETTINGS: WritableSetting[] = [
  "user_name",
  "ai_provider",
  "claude_code_token",
  "claude_code_model",
  "gemini_api_key",
  "gemini_model",
  "gemini_free_data_consent",
  "gemini_paid_model_confirmed_for",
  "copilot_data_consent",
  "copilot_model",
  "auto_generate",
  "whisper_language",
  "whisper_model",
  "whisper_device",
  "keep_audio",
  "recording_hotkey",
  "meeting_name_template",
  "sidebar_pinned",
]

export function pickWritable(form: SettingsForm): SettingsUpdate {
  const out: SettingsUpdate = {}
  for (const key of WRITABLE_SETTINGS) {
    const value = form[key]
    if (typeof value === "string") out[key] = value
  }
  return out
}

export function useSettings() {
  const apiReady = useApiReady()
  return useQuery({
    queryKey: ["settings"],
    queryFn: () => api<Settings>("/api/settings"),
    enabled: apiReady,
  })
}

export function useUpdateSettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: SettingsUpdate) =>
      api<Settings>("/api/settings", { method: "PUT", body: JSON.stringify(data) }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["settings"] })
      qc.invalidateQueries({ queryKey: ["ai-health"] })
    },
  })
}
