// @vitest-environment jsdom

import { cleanup, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { SettingsModal } from "./SettingsModal"

const mocks = vi.hoisted(() => ({
  settings: null as Record<string, unknown> | null,
  aiHealth: null as Record<string, unknown> | null,
  copilotModels: [] as Array<{ id: string; name: string }>,
  copilotModelsError: null as Error | null,
  update: vi.fn(),
  refreshAIHealth: vi.fn(),
  refreshCopilotModels: vi.fn(),
}))

vi.mock("../../hooks/useSettings", () => ({
  useSettings: () => ({ data: mocks.settings }),
  useUpdateSettings: () => ({ mutateAsync: mocks.update, isPending: false }),
  pickWritable: (form: Record<string, unknown>) => {
    const keys = [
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
    ]
    return Object.fromEntries(keys.flatMap(key =>
      typeof form[key] === "string" ? [[key, form[key]]] : []
    ))
  },
}))

vi.mock("../../hooks/useAIConfigured", () => ({
  useAIHealth: () => ({ data: mocks.aiHealth, refetch: mocks.refreshAIHealth }),
  useCopilotModels: () => ({
    data: mocks.copilotModels,
    isFetching: false,
    isError: mocks.copilotModelsError !== null,
    error: mocks.copilotModelsError,
    refetch: mocks.refreshCopilotModels,
  }),
  useAIConfigured: () => ({ configured: false }),
  useAITest: () => ({ mutate: vi.fn(), isPending: false, isSuccess: false, isError: false, reset: vi.fn() }),
  useClaudeLogin: () => ({ mutateAsync: vi.fn(), isPending: false, isSuccess: false, isError: false, reset: vi.fn() }),
  useCopilotLogin: () => ({ mutateAsync: vi.fn(), isPending: false, isSuccess: false, isError: false, reset: vi.fn() }),
}))

vi.mock("../../hooks/useAudioHealth", () => ({
  useAudioHealth: () => ({ data: undefined }),
}))

const defaultSettings = {
  user_name: "",
  ai_provider: "claude-code",
  claude_code_token_configured: false,
  claude_code_model: "",
  gemini_api_key_configured: false,
  gemini_model: "gemini-3.8-flash",
  gemini_free_data_consent: "false",
  gemini_paid_model_confirmed_for: "",
  copilot_data_consent: "false",
  copilot_model: "auto",
  auto_generate: "false",
  whisper_language: "pt",
  whisper_model: "medium",
  whisper_device: "auto",
  keep_audio: "false",
  recording_hotkey: "ctrl+shift+r",
  meeting_name_template: "Reunião {date}",
  sidebar_pinned: "false",
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  mocks.update.mockReset()
  mocks.aiHealth = null
  mocks.copilotModels = []
  mocks.copilotModelsError = null
  mocks.refreshAIHealth.mockReset()
  mocks.refreshCopilotModels.mockReset()
})

describe("SettingsModal Gemini provider", () => {
  it("requires and persists free-tier data consent before enabling Gemini Free", async () => {
    mocks.settings = { ...defaultSettings }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Provedor de IA"), "gemini-api")
    await user.type(screen.getByLabelText(/Chave da Gemini API/), "test-key")
    vi.spyOn(window, "confirm").mockReturnValue(true)
    await user.click(screen.getByRole("button", { name: "Salvar" }))

    await waitFor(() => expect(mocks.update).toHaveBeenCalled())
    const updates = mocks.update.mock.calls[0][0]
    expect(window.confirm).toHaveBeenCalledWith(expect.stringContaining("revisão humana"))
    expect(updates).toMatchObject({
      ai_provider: "gemini-api",
      gemini_api_key: "test-key",
      gemini_free_data_consent: "true",
    })

  })

  it("requires model-specific confirmation before enabling a paid model", async () => {
    mocks.settings = { ...defaultSettings, gemini_free_data_consent: "true" }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Provedor de IA"), "gemini-api")
    await user.type(screen.getByLabelText(/Chave da Gemini API/), "test-key")
    await user.selectOptions(screen.getByLabelText("Modelo Gemini"), "gemini-4-argon")
    vi.spyOn(window, "confirm").mockReturnValue(true)
    await user.click(screen.getByRole("button", { name: "Salvar" }))

    await waitFor(() => expect(mocks.update).toHaveBeenCalled())
    const updates = mocks.update.mock.calls[0][0]
    expect(window.confirm).toHaveBeenCalledWith(expect.stringContaining("pode gerar cobranças"))
    expect(updates).toMatchObject({
      ai_provider: "gemini-api",
      gemini_model: "gemini-4-argon",
      gemini_paid_model_confirmed_for: "gemini-4-argon",
    })
  })

  it("does not save a paid model when the user declines confirmation", async () => {
    mocks.settings = { ...defaultSettings, gemini_api_key_configured: true }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Provedor de IA"), "gemini-api")
    await user.selectOptions(screen.getByLabelText("Modelo Gemini"), "gemini-4-argon")
    vi.spyOn(window, "confirm").mockReturnValue(false)
    await user.click(screen.getByRole("button", { name: "Salvar" }))

    expect(mocks.update).not.toHaveBeenCalled()
  })
})

describe("SettingsModal GitHub Copilot provider", () => {
  it("requires explicit data consent before enabling Copilot", async () => {
    mocks.settings = { ...defaultSettings }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Provedor de IA"), "github-copilot")
    await user.click(screen.getByRole("button", { name: "Salvar" }))

    expect((await screen.findByRole("alert")).textContent).toContain("Confirme o envio e o tratamento de dados")
    expect(mocks.update).not.toHaveBeenCalled()
  })

  it("persists Copilot consent together with the provider selection", async () => {
    mocks.settings = { ...defaultSettings }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Provedor de IA"), "github-copilot")
    await user.click(screen.getByRole("checkbox"))
    await user.click(screen.getByRole("button", { name: "Salvar" }))

    await waitFor(() => expect(mocks.update).toHaveBeenCalled())
    expect(mocks.update.mock.calls[0][0]).toMatchObject({
      ai_provider: "github-copilot",
      copilot_data_consent: "true",
    })
  })

  it("does not refresh Copilot status before provider and consent are saved", async () => {
    mocks.settings = { ...defaultSettings }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Provedor de IA"), "github-copilot")
    await user.click(screen.getByRole("checkbox"))

    const refresh = screen.getByRole("button", { name: "Atualizar status" })
    expect(refresh).toHaveProperty("disabled", true)
    expect(screen.getByText("Salve as alterações para consultar o status da autenticação.")).toBeTruthy()
    expect(mocks.refreshAIHealth).not.toHaveBeenCalled()
  })

  it("shows errors returned by the Copilot authentication check", async () => {
    mocks.settings = {
      ...defaultSettings,
      ai_provider: "github-copilot",
      copilot_data_consent: "true",
    }
    mocks.aiHealth = {
      configured: true,
      valid: false,
      error: "check Copilot authentication failed",
    }
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))

    expect(screen.getByRole("alert").textContent).toContain("check Copilot authentication failed")
  })

  it("persists a model selected from the authenticated Copilot catalog", async () => {
    mocks.settings = {
      ...defaultSettings,
      ai_provider: "github-copilot",
      copilot_data_consent: "true",
    }
    mocks.aiHealth = { configured: true, valid: true }
    mocks.copilotModels = [{ id: "gpt-5.3", name: "GPT-5.3" }]
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))
    await user.selectOptions(screen.getByLabelText("Modelo GitHub Copilot"), "gpt-5.3")
    await user.click(screen.getByRole("button", { name: "Salvar" }))

    await waitFor(() => expect(mocks.update).toHaveBeenCalled())
    expect(mocks.update.mock.calls[0][0]).toMatchObject({
      copilot_model: "gpt-5.3",
    })
  })

  it("keeps an unavailable saved model and offers retry when the catalog fails", async () => {
    mocks.settings = {
      ...defaultSettings,
      ai_provider: "github-copilot",
      copilot_data_consent: "true",
      copilot_model: "retired-model",
    }
    mocks.aiHealth = { configured: true, valid: true }
    mocks.copilotModels = [{ id: "gpt-5.3", name: "GPT-5.3" }]
    mocks.copilotModelsError = new Error("model catalog unavailable")
    const user = userEvent.setup()
    render(<SettingsModal open onClose={vi.fn()} />)
    await user.click(screen.getByRole("button", { name: "IA" }))

    expect(screen.getByRole("option", { name: "retired-model (não listado na conta)" })).toHaveProperty("selected", true)
    expect(screen.getByRole("alert").textContent).toContain("model catalog unavailable")
    await user.click(screen.getByRole("button", { name: "Tentar novamente" }))
    expect(mocks.refreshCopilotModels).toHaveBeenCalled()
  })
})
