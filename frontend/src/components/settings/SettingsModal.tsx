import { useState, useEffect, useCallback, useRef } from "react"
import { X, Eye, EyeOff } from "lucide-react"
import { useSettings, useUpdateSettings, pickWritable, type SettingsForm } from "../../hooks/useSettings"
import { useAIConfigured, useAIHealth, useAITest, useClaudeLogin, useCopilotLogin, useCopilotModels } from "../../hooks/useAIConfigured"
import { useAudioHealth } from "../../hooks/useAudioHealth"
import { Button } from "../ui/button"
import { cn } from "../../lib/utils"
import { formatHotkey } from "../../lib/formatHotkey"
import { Dialog } from "../ui/Dialog"

interface Props {
  open: boolean
  onClose: () => void
}

const CLAUDE_MODEL_ALIASES = [
  { value: "",       label: "Padrão da assinatura" },
  { value: "haiku",  label: "haiku — mais rápido, menos detalhado" },
  { value: "sonnet", label: "sonnet — equilibrado" },
  { value: "opus",   label: "opus — mais capaz, mais lento" },
]

const GEMINI_MODELS = [
  { value: "gemini-3.8-flash", label: "gemini-3.8-flash — gratuito" },
  { value: "gemini-4-argon", label: "gemini-4-argon — pago" },
]
const DEFAULT_GEMINI_MODEL = "gemini-3.8-flash"
const DEFAULT_COPILOT_MODEL = "auto"

const WHISPER_LANGUAGES = [
  { value: "pt",   label: "Português (pt)" },
  { value: "en",   label: "Inglês (en)" },
  { value: "es",   label: "Espanhol (es)" },
  { value: "auto", label: "Detectar automaticamente" },
]

const WHISPER_MODELS = [
  { value: "tiny",   label: "tiny — mais rápido, menos preciso" },
  { value: "base",   label: "base — equilíbrio básico" },
  { value: "small",  label: "small — boa precisão, rápido" },
  { value: "medium", label: "medium — alta precisão (padrão)" },
  { value: "large",  label: "large — máxima precisão, mais lento" },
]

const WHISPER_DEVICES = [
  { value: "auto", label: "Auto (recomendado)" },
  { value: "gpu",  label: "GPU" },
  { value: "cpu",  label: "CPU" },
]

function HotkeyCapture({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const [listening, setListening] = useState(false)

  useEffect(() => {
    if (!listening) return
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") {
        e.preventDefault()
        setListening(false)
        return
      }
      e.preventDefault()
      const parts: string[] = []
      if (e.ctrlKey)  parts.push("ctrl")
      if (e.shiftKey) parts.push("shift")
      if (e.altKey)   parts.push("alt")
      const key = e.key.toLowerCase()
      if (!["control", "shift", "alt", "meta"].includes(key) && key.length === 1) {
        parts.push(key)
        onChange(parts.join("+"))
        setListening(false)
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [listening, onChange])

  const display = formatHotkey(value)

  return (
    <div className="flex items-center gap-2 mt-1">
      <button
        type="button"
        aria-label="Capturar atalho de gravação"
        aria-pressed={listening}
        onClick={() => setListening(l => !l)}
        className={cn(
          "flex-1 text-sm rounded-xl px-3 py-2 text-left border transition-colors font-mono",
          listening
            ? "bg-primary/10 border-primary text-primary animate-pulse"
            : "bg-[#111111] border-border text-foreground hover:border-primary/50"
        )}
      >
        {listening ? "Pressione o atalho..." : display}
      </button>
      <Button
        variant="outline"
        size="sm"
        onClick={() => { onChange("ctrl+shift+r"); setListening(false) }}
        aria-label="Restaurar atalho padrão"
      >
        Restaurar
      </Button>
    </div>
  )
}

export function SettingsModal(props: Props) {
  const { data: settings } = useSettings()
  if (!props.open) return null
  const settingsKey = settings ? JSON.stringify(settings) : "loading"
  return <SettingsModalContent key={settingsKey} {...props} settings={settings} />
}

function SettingsModalContent({
  onClose,
  settings,
}: Props & { settings: SettingsForm | undefined }) {
  const update = useUpdateSettings()

  const login = useClaudeLogin()
  const copilotLogin = useCopilotLogin()
  const test = useAITest()
  const { configured: savedAIConfigured } = useAIConfigured()
  const { data: aiHealth, refetch: refreshAIHealth, isFetching: aiHealthFetching } = useAIHealth()
  const { data: audioHealth } = useAudioHealth()

  const [form, setForm] = useState<SettingsForm>(() => settings ?? {})
  const [showKey, setShowKey] = useState(false)
  const [showGeminiKey, setShowGeminiKey] = useState(false)
  const [error, setError] = useState("")
  const [activeTab, setActiveTab] = useState<"geral" | "ia" | "transcricao" | "atalhos">("geral")
  const copilotModelsQuery = useCopilotModels(
    activeTab === "ia" &&
      settings?.ai_provider === "github-copilot" &&
      settings.copilot_data_consent === "true" &&
      aiHealth?.valid === true &&
      !aiHealthFetching
  )
  const [customModel, setCustomModel] = useState(() => {
    const model = settings?.claude_code_model ?? ""
    return model !== "" && !CLAUDE_MODEL_ALIASES.some(m => m.value === model)
  })
  const [customGeminiModel, setCustomGeminiModel] = useState(() => {
    const model = settings?.gemini_model ?? DEFAULT_GEMINI_MODEL
    return model !== "" && !GEMINI_MODELS.some(m => m.value === model)
  })
  const tokenInputRef = useRef<HTMLInputElement>(null)

  const handleHotkeyChange = useCallback(
    (v: string) => setForm(f => ({ ...f, recording_hotkey: v })),
    []
  )

  function set<K extends keyof SettingsForm>(key: K, value: SettingsForm[K]) {
    setForm(f => ({ ...f, [key]: value }))
  }

  function handleClose() {
    login.reset()
    copilotLogin.reset()
    test.reset()
    onClose()
  }

  async function handleSave() {
    setError("")
    try {
      const updates = pickWritable(form)
      const provider = form.ai_provider ?? settings?.ai_provider ?? "claude-code"
      const geminiModel = form.gemini_model || DEFAULT_GEMINI_MODEL
      if (provider === "github-copilot" && form.copilot_data_consent !== "true") {
        setError("Confirme o envio e o tratamento de dados do GitHub Copilot antes de habilitar o provedor.")
        return
      }
      if (provider === "gemini-api" && geminiModel === DEFAULT_GEMINI_MODEL &&
          form.gemini_free_data_consent !== "true" && settings?.gemini_free_data_consent !== "true") {
        const accepted = window.confirm(
          "O nível gratuito do Gemini pode usar prompts e respostas para melhorar produtos Google, inclusive com revisão humana. Não envie conteúdo pessoal, confidencial ou sensível. Deseja habilitar o Gemini Free?"
        )
        if (!accepted) return
        updates.gemini_free_data_consent = "true"
      }
      if (provider === "gemini-api" && geminiModel !== DEFAULT_GEMINI_MODEL &&
          form.gemini_paid_model_confirmed_for !== geminiModel) {
        const accepted = window.confirm(
          `O modelo ${geminiModel} pode gerar cobranças na Gemini API. O custo depende do uso e dos preços atuais da Google. Deseja habilitar este modelo pago?`
        )
        if (!accepted) return
        updates.gemini_paid_model_confirmed_for = geminiModel
      }
      await update.mutateAsync(updates)
      handleClose()
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Erro ao salvar")
    }
  }

  async function handleLogin() {
    test.reset()
    try {
      await login.mutateAsync()
      tokenInputRef.current?.focus()
    } catch {
      // erro exibido pelo estado da mutation
    }
  }

  async function handleCopilotLogin() {
    test.reset()
    try {
      await copilotLogin.mutateAsync()
    } catch {
      // erro exibido pelo estado da mutation
    }
  }

  // Status e teste de conexão refletem o token PERSISTIDO — é o que o backend usa.
  const hasToken = settings?.claude_code_token_configured ?? false
  const hasGeminiKey = settings?.gemini_api_key_configured ?? false
  const provider = form.ai_provider ?? settings?.ai_provider ?? "claude-code"
  const model = form.claude_code_model ?? ""
  const geminiModel = form.gemini_model || settings?.gemini_model || DEFAULT_GEMINI_MODEL
  const copilotModel = form.copilot_model ?? settings?.copilot_model ?? DEFAULT_COPILOT_MODEL
  const canCheckCopilotStatus =
    provider === "github-copilot" &&
    settings?.ai_provider === "github-copilot" &&
    settings.copilot_data_consent === "true" &&
    form.copilot_data_consent === "true"
  const copilotAuthenticated = canCheckCopilotStatus && aiHealth?.valid === true
  const providerConfigured = provider === "gemini-api"
    ? hasGeminiKey && (
      geminiModel === DEFAULT_GEMINI_MODEL
        ? form.gemini_free_data_consent === "true"
        : form.gemini_paid_model_confirmed_for === geminiModel
    )
    : provider === "github-copilot"
      ? form.copilot_data_consent === "true" && copilotAuthenticated
      : provider === "claude-code" && hasToken
  const aiDirty =
    form.ai_provider !== undefined && form.ai_provider !== (settings?.ai_provider ?? "claude-code") ||
    form.claude_code_token !== undefined ||
    (settings?.claude_code_model ?? "") !== model ||
    form.gemini_api_key !== undefined ||
    (settings?.gemini_model ?? DEFAULT_GEMINI_MODEL) !== geminiModel ||
    form.gemini_free_data_consent !== settings?.gemini_free_data_consent ||
    form.gemini_paid_model_confirmed_for !== settings?.gemini_paid_model_confirmed_for ||
    form.copilot_data_consent !== settings?.copilot_data_consent ||
    (settings?.copilot_model ?? DEFAULT_COPILOT_MODEL) !== copilotModel

  const gpuVram = audioHealth?.gpu_vram_mb
  const backendLabel = audioHealth?.gpu_backend === "cuda" ? "CUDA" : audioHealth?.gpu_backend === "vulkan" ? "Vulkan" : null
  const gpuScan = audioHealth?.gpu_available
    ? `GPU detectada: ${audioHealth.gpu_name || "GPU"}${gpuVram ? ` (${Math.round(gpuVram / 1024)} GB)` : ""}${backendLabel ? ` · ${backendLabel}` : ""}`
    : audioHealth?.gpu_name
      ? `${audioHealth.gpu_name} sem suporte de GPU — transcrição em CPU`
      : "Nenhuma GPU compatível — transcrição em CPU"
  const effectiveDevice = audioHealth?.device ?? ""
  const showGgmlDownloadNote = audioHealth?.gpu_backend === "vulkan" && !audioHealth?.vulkan_model_ready

  return (
    <Dialog
      open
      onClose={handleClose}
      labelledBy="settings-modal-title"
      overlayClassName="bg-black/70"
      panelClassName="bg-[#1a1a1a] border border-border rounded-2xl shadow-2xl w-[440px] max-h-[90vh] flex flex-col"
    >
        {/* header */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-border">
          <h2 id="settings-modal-title" className="font-semibold text-sm text-foreground">Configurações</h2>
          <Button variant="ghost" size="icon" onClick={handleClose} aria-label="Fechar configurações"><X size={16} /></Button>
        </div>

        {/* tabs */}
        <div className="flex border-b border-border">
          {(["geral", "ia", "transcricao", "atalhos"] as const).map(tab => (
            <button
              key={tab}
              type="button"
              aria-pressed={activeTab === tab}
              onClick={() => setActiveTab(tab)}
              className={cn(
                "px-4 py-2.5 text-xs transition-colors border-b-2 -mb-px",
                activeTab === tab
                  ? "border-primary text-foreground font-medium"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              {tab === "ia" ? "IA" : tab === "transcricao" ? "Transcrição" : tab.charAt(0).toUpperCase() + tab.slice(1)}
            </button>
          ))}
        </div>

        {/* tab content */}
        <div className="overflow-y-auto flex-1">
          {/* Aba Geral */}
          {activeTab === "geral" && (
            <div className="px-5 py-4 space-y-4">
              <div>
                <label htmlFor="settings-user-name" className="text-xs text-muted-foreground">Nome do usuário</label>
                <input
                  id="settings-user-name"
                  value={form.user_name ?? ""}
                  onChange={e => set("user_name", e.target.value)}
                  placeholder="Seu nome completo (ex: Leonardo Bellei)"
                  className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none focus:ring-1 focus:ring-primary bg-[#111111] border border-border text-foreground placeholder:text-muted-foreground/60"
                />
                <p className="text-[10px] text-muted-foreground/60 mt-1">Usado para identificar o autor nas reuniões</p>
              </div>
              <div>
                <label htmlFor="settings-meeting-name-template" className="text-xs text-muted-foreground">Template de nome de reunião</label>
                <input
                  id="settings-meeting-name-template"
                  value={form.meeting_name_template ?? "Reunião {date}"}
                  onChange={e => set("meeting_name_template", e.target.value)}
                  placeholder="Reunião {date}"
                  className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none focus:ring-1 focus:ring-primary bg-[#111111] border border-border text-foreground placeholder:text-muted-foreground/60"
                />
                <p className="text-[10px] text-muted-foreground/60 mt-1">
                  Usado ao iniciar por atalho. Variáveis: {"{date}"} (dd/mm/aaaa), {"{time}"} (hh:mm)
                </p>
              </div>
            </div>
          )}

          {/* Aba IA */}
          {activeTab === "ia" && (
            <div className="px-5 py-4 space-y-4">
              <div>
                <label htmlFor="settings-ai-provider" className="text-xs text-muted-foreground">Provedor de IA</label>
                <select
                  id="settings-ai-provider"
                  value={provider}
                  onChange={e => set("ai_provider", e.target.value)}
                  className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                >
                  <option value="claude-code">Claude Code (assinatura)</option>
                  <option value="gemini-api">Google Gemini API</option>
                  <option value="github-copilot">GitHub Copilot (assinatura)</option>
                </select>
              </div>

              {/* status da conexão */}
              <div>
                <label className="text-xs text-muted-foreground">Provedor selecionado</label>
                <p className={cn("text-sm mt-1", providerConfigured ? "text-emerald-500" : "text-amber-500")}>
                  {providerConfigured ? "Configurado" : "Configuração incompleta"}
                </p>
                <p className="text-[10px] text-muted-foreground/60 mt-1">
                  {provider === "gemini-api"
                    ? "O teste de conexão é explícito; a verificação de status não chama a API."
                    : provider === "github-copilot"
                      ? copilotAuthenticated
                        ? "Conectado à sua conta GitHub Copilot. As etapas de geração consomem a cota do seu plano."
                      : canCheckCopilotStatus
                        ? "Não conectado. Use o console para entrar com GitHub Copilot; verificar o status não gera prompts."
                        : "Salve o provedor e o consentimento antes de verificar a autenticação."
                    : "Os resumos usam sua assinatura do Claude Code — não há cobrança por API."}
                </p>
              </div>

              {provider === "github-copilot" && (
                <>
                  <div>
                    <Button variant="outline" size="sm" onClick={handleCopilotLogin} disabled={copilotLogin.isPending}>
                      {copilotLogin.isPending ? "Abrindo terminal…" : "Conectar com GitHub Copilot"}
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => void refreshAIHealth()}
                      disabled={!canCheckCopilotStatus}
                      className="ml-1"
                    >
                      Atualizar status
                    </Button>
                    {copilotLogin.isSuccess && (
                      <p className="text-[11px] text-foreground mt-2 rounded-xl border border-primary/40 bg-primary/10 px-3 py-2">
                        Um console foi aberto. Conclua o login do Copilot nele e depois atualize o status.
                      </p>
                    )}
                    {copilotLogin.isError && (
                      <p role="alert" className="text-[11px] text-destructive mt-2">{copilotLogin.error.message}</p>
                    )}
                    {canCheckCopilotStatus && aiHealth?.error && (
                      <p role="alert" className="text-[11px] text-destructive mt-2">
                        Falha ao verificar autenticação: {aiHealth.error}
                      </p>
                    )}
                    {!canCheckCopilotStatus && (
                      <p className="text-[10px] text-muted-foreground/60 mt-2">
                        Salve as alterações para consultar o status da autenticação.
                      </p>
                    )}
                  </div>
                  <p className="text-[10px] text-amber-500/90 rounded-xl border border-amber-500/30 bg-amber-500/5 px-3 py-2">
                    A transcrição e as notas são enviadas ao GitHub Copilot para geração. Nos termos de contas individuais, inputs e respostas podem ser usados para desenvolver e melhorar modelos, salvo se você desativar esse uso nas <a className="underline" href="https://github.com/settings/copilot" target="_blank" rel="noreferrer">configurações do GitHub</a>. Não envie conteúdo pessoal, confidencial ou sensível. As chamadas consomem os limites e a cota do seu plano Copilot.
                  </p>
                  <label className="flex items-start gap-2 text-[10px] text-foreground">
                    <input
                      type="checkbox"
                      checked={form.copilot_data_consent === "true"}
                      onChange={e => set("copilot_data_consent", e.target.checked ? "true" : "false")}
                    />
                    <span>Confirmo que entendi o envio e o tratamento de dados pelo GitHub Copilot e autorizo habilitar este provedor.</span>
                  </label>
                  <div>
                    <label htmlFor="settings-copilot-model" className="text-xs text-muted-foreground">
                      Modelo GitHub Copilot
                    </label>
                    <select
                      id="settings-copilot-model"
                      value={copilotModel}
                      onChange={e => set("copilot_model", e.target.value)}
                      className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                    >
                      <option value={DEFAULT_COPILOT_MODEL}>Auto (recomendado)</option>
                      {copilotModel !== DEFAULT_COPILOT_MODEL &&
                        !copilotModelsQuery.data?.some(item => item.id === copilotModel) && (
                          <option value={copilotModel}>{copilotModel} (não listado na conta)</option>
                        )}
                      {copilotModelsQuery.data?.filter(item => item.id !== DEFAULT_COPILOT_MODEL).map(item => (
                        <option key={item.id} value={item.id}>
                          {item.name === item.id ? item.name : `${item.name} (${item.id})`}
                        </option>
                      ))}
                    </select>
                    {copilotModelsQuery.isFetching && (
                      <p className="text-[10px] text-muted-foreground/60 mt-1">
                        Carregando modelos disponíveis na sua conta…
                      </p>
                    )}
                    {copilotModelsQuery.isError && (
                      <div className="flex items-center justify-between gap-2 mt-1">
                        <p role="alert" className="text-[10px] text-destructive">
                          Falha ao carregar modelos: {copilotModelsQuery.error.message}
                        </p>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => void copilotModelsQuery.refetch()}
                        >
                          Tentar novamente
                        </Button>
                      </div>
                    )}
                    {!copilotModelsQuery.isFetching && !copilotModelsQuery.isError &&
                      !copilotModelsQuery.data && (
                        <p className="text-[10px] text-muted-foreground/60 mt-1">
                          {settings?.ai_provider !== "github-copilot" || settings.copilot_data_consent !== "true"
                            ? "Salve o provedor e o consentimento para carregar os modelos disponíveis."
                            : aiHealth?.valid !== true
                              ? "Conecte sua conta Copilot e atualize o status para carregar os modelos."
                              : "A lista mostra os modelos disponíveis na sua conta. Auto deixa o Copilot escolher."}
                        </p>
                      )}
                    {copilotModelsQuery.data?.length === 0 && (
                      <p className="text-[10px] text-muted-foreground/60 mt-1">
                        Nenhum modelo listado para esta conta; Auto continua disponível.
                      </p>
                    )}
                  </div>
                </>
              )}

              {provider === "claude-code" && (
                <>
              {/* login */}
              <div>
                <Button variant="outline" size="sm" onClick={handleLogin} disabled={login.isPending}>
                  {login.isPending ? "Abrindo terminal…" : "Conectar com Claude"}
                </Button>
                {login.isSuccess && (
                  <p className="text-[11px] text-foreground mt-2 rounded-xl border border-primary/40 bg-primary/10 px-3 py-2">
                    Uma janela de terminal foi aberta. Autorize no navegador, copie o token exibido
                    no terminal e cole no campo abaixo.
                  </p>
                )}
                {login.isError && (
                  <p role="alert" className="text-[11px] text-destructive mt-2">{login.error.message}</p>
                )}
              </div>

              {/* token */}
              <div>
                <label htmlFor="settings-claude-token" className="text-xs text-muted-foreground">
                  Token {!hasToken && <span className="text-destructive">*</span>}
                </label>
                <div className="flex gap-1 mt-1">
                  <input
                    id="settings-claude-token"
                    ref={tokenInputRef}
                    type={showKey ? "text" : "password"}
                    value={form.claude_code_token ?? ""}
                    onChange={e => set("claude_code_token", e.target.value)}
                    placeholder={hasToken ? "Deixe em branco para manter o token atual" : "sk-ant-oat01-..."}
                    className="flex-1 text-sm rounded-xl px-3 py-2 focus:outline-none focus:ring-1 focus:ring-primary bg-[#111111] border border-border text-foreground font-mono placeholder:text-muted-foreground/60 placeholder:font-sans"
                  />
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => setShowKey(v => !v)}
                    aria-label={showKey ? "Ocultar token" : "Mostrar token"}
                  >
                    {showKey ? <EyeOff size={14} /> : <Eye size={14} />}
                  </Button>
                </div>
                {hasToken && (
                  <p className="text-[10px] text-muted-foreground/60 mt-1">
                    Informe um novo token para substituí-lo ou remova o token salvo.
                  </p>
                )}
                {hasToken && (
                  <button
                    type="button"
                    onClick={() => set("claude_code_token", "")}
                    className="text-[10px] text-destructive hover:underline mt-1"
                  >
                    Remover token salvo
                  </button>
                )}
                {!hasToken && (
                  <p className="text-[10px] text-amber-500 mt-1">Necessário para gerar resumos, pontos-chave e tarefas.</p>
                )}
              </div>

              {/* model */}
              <div>
                <label htmlFor="settings-claude-model" className="text-xs text-muted-foreground">Modelo</label>
                <select
                  id="settings-claude-model"
                  value={customModel ? "custom" : model}
                  onChange={e => {
                    if (e.target.value === "custom") {
                      setCustomModel(true)
                      return
                    }
                    setCustomModel(false)
                    set("claude_code_model", e.target.value)
                  }}
                  className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                >
                  {CLAUDE_MODEL_ALIASES.map(m => (
                    <option key={m.value} value={m.value}>{m.label}</option>
                  ))}
                  <option value="custom">Outro…</option>
                </select>
                {customModel && (
                  <input
                    aria-label="ID personalizado do modelo Claude"
                    value={model}
                    onChange={e => set("claude_code_model", e.target.value)}
                    placeholder="claude-sonnet-4-6"
                    className="w-full mt-2 text-sm rounded-xl px-3 py-2 focus:outline-none focus:ring-1 focus:ring-primary bg-[#111111] border border-border text-foreground font-mono placeholder:text-muted-foreground/60 placeholder:font-sans"
                  />
                )}
                <p className="text-[10px] text-muted-foreground/60 mt-1">
                  Use “Outro…” para digitar o id completo de um modelo específico.
                </p>
              </div>
                </>
              )}

              {provider === "gemini-api" && (
                <>
                  <div>
                    <label htmlFor="settings-gemini-api-key" className="text-xs text-muted-foreground">
                      Chave da Gemini API {!hasGeminiKey && <span className="text-destructive">*</span>}
                    </label>
                    <div className="flex gap-1 mt-1">
                      <input
                        id="settings-gemini-api-key"
                        type={showGeminiKey ? "text" : "password"}
                        value={form.gemini_api_key ?? ""}
                        onChange={e => set("gemini_api_key", e.target.value)}
                        placeholder={hasGeminiKey ? "Deixe em branco para manter a chave atual" : "Cole sua chave da Gemini API"}
                        className="flex-1 text-sm rounded-xl px-3 py-2 focus:outline-none focus:ring-1 focus:ring-primary bg-[#111111] border border-border text-foreground font-mono placeholder:text-muted-foreground/60 placeholder:font-sans"
                      />
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => setShowGeminiKey(v => !v)}
                        aria-label={showGeminiKey ? "Ocultar chave Gemini" : "Mostrar chave Gemini"}
                      >
                        {showGeminiKey ? <EyeOff size={14} /> : <Eye size={14} />}
                      </Button>
                    </div>
                    {hasGeminiKey ? (
                      <button
                        type="button"
                        onClick={() => set("gemini_api_key", "")}
                        className="text-[10px] text-destructive hover:underline mt-1"
                      >
                        Remover chave salva
                      </button>
                    ) : (
                      <p className="text-[10px] text-amber-500 mt-1">Necessária para usar a Gemini API. A chave fica no SQLite local sem criptografia em repouso e não é devolvida pela API.</p>
                    )}
                  </div>

                  <div>
                    <label htmlFor="settings-gemini-model" className="text-xs text-muted-foreground">Modelo Gemini</label>
                    <select
                      id="settings-gemini-model"
                      value={customGeminiModel ? "custom" : geminiModel}
                      onChange={e => {
                        if (e.target.value === "custom") {
                          setCustomGeminiModel(true)
                          return
                        }
                        setCustomGeminiModel(false)
                        set("gemini_model", e.target.value)
                      }}
                      className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                    >
                      {GEMINI_MODELS.map(m => (
                        <option key={m.value} value={m.value}>{m.label}</option>
                      ))}
                      <option value="custom">Outro… (tratado como pago)</option>
                    </select>
                    {customGeminiModel && (
                      <input
                        aria-label="ID personalizado do modelo Gemini"
                        value={geminiModel}
                        onChange={e => set("gemini_model", e.target.value)}
                        placeholder="ID do modelo"
                        className="w-full mt-2 text-sm rounded-xl px-3 py-2 focus:outline-none focus:ring-1 focus:ring-primary bg-[#111111] border border-border text-foreground font-mono placeholder:text-muted-foreground/60 placeholder:font-sans"
                      />
                    )}
                  </div>

                  <p className="text-[10px] text-amber-500/90 rounded-xl border border-amber-500/30 bg-amber-500/5 px-3 py-2">
                    As transcrições serão enviadas à Google. O nível gratuito pode usar prompts e respostas para melhorar produtos, inclusive com revisão humana; não envie dados pessoais, confidenciais ou sensíveis. Modelos pagos podem gerar cobranças conforme os preços atuais da Google.
                  </p>
                  {geminiModel === DEFAULT_GEMINI_MODEL && (
                    <label className="flex items-start gap-2 text-[10px] text-foreground">
                      <input
                        type="checkbox"
                        checked={form.gemini_free_data_consent === "true"}
                        onChange={e => set("gemini_free_data_consent", e.target.checked ? "true" : "false")}
                      />
                      <span>Confirmo que entendi o tratamento de dados do nível gratuito e não enviarei conteúdo sensível.</span>
                    </label>
                  )}
                  <p className="text-[10px] text-muted-foreground/60">
                    Consulte os <a className="underline" href="https://ai.google.dev/gemini-api/terms" target="_blank" rel="noreferrer">termos</a> e os <a className="underline" href="https://ai.google.dev/gemini-api/docs/pricing" target="_blank" rel="noreferrer">preços e limites</a> atuais.
                  </p>
                </>
              )}

              {/* teste de conexão */}
              <div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => test.mutate()}
                  disabled={test.isPending || !savedAIConfigured || aiDirty}
                  title={aiDirty ? "Salve as alterações antes de testar" : undefined}
                >
                  {test.isPending ? "Testando…" : "Testar conexão"}
                </Button>
                {aiDirty && savedAIConfigured && (
                  <p className="text-[10px] text-muted-foreground/60 mt-2">
                    Salve as alterações para testar a configuração atual.
                  </p>
                )}
                {test.isSuccess && (
                  <p className="text-[11px] text-emerald-500 mt-2">Conexão OK.</p>
                )}
                {test.isError && (
                  <p role="alert" className="text-[11px] text-destructive mt-2">{test.error.message}</p>
                )}
              </div>

              {/* auto generate toggle */}
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-xs text-foreground">Auto-gerar ao terminar gravação</p>
                  <p className="text-[10px] text-muted-foreground/60 mt-0.5">
                    {providerConfigured
                      ? "Gera resumo, pontos-chave e tarefas automaticamente"
                      : "Configure o provedor selecionado para habilitar"}
                  </p>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={form.auto_generate === "true" && providerConfigured}
                  aria-label="Gerar resumo, pontos-chave e tarefas automaticamente"
                  disabled={!providerConfigured}
                  title={!providerConfigured ? "Configure o provedor selecionado para habilitar" : undefined}
                  onClick={() => set("auto_generate", form.auto_generate === "true" ? "false" : "true")}
                  className={cn(
                    "w-10 h-6 rounded-full transition-colors relative flex-shrink-0",
                    form.auto_generate === "true" && providerConfigured ? "bg-primary" : "bg-muted",
                    !providerConfigured && "opacity-50 cursor-not-allowed"
                  )}
                >
                  <span className={cn(
                    "absolute top-1 w-4 h-4 bg-white rounded-full shadow transition-all",
                    form.auto_generate === "true" ? "right-1" : "left-1"
                  )} />
                </button>
              </div>
            </div>
          )}

          {/* Aba Transcrição */}
          {activeTab === "transcricao" && (
            <div className="px-5 py-4 space-y-4">
              <div>
                <label htmlFor="settings-whisper-language" className="text-xs text-muted-foreground">Idioma do áudio</label>
                <select
                  id="settings-whisper-language"
                  value={form.whisper_language ?? "pt"}
                  onChange={e => set("whisper_language", e.target.value)}
                  className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                >
                  {WHISPER_LANGUAGES.map(l => (
                    <option key={l.value} value={l.value}>{l.label}</option>
                  ))}
                </select>
                <p className="text-[10px] text-muted-foreground/60 mt-1">Idioma principal das reuniões gravadas</p>
              </div>

              <div>
                <label htmlFor="settings-whisper-model" className="text-xs text-muted-foreground">Modelo Whisper</label>
                <select
                  id="settings-whisper-model"
                  value={form.whisper_model ?? "medium"}
                  onChange={e => set("whisper_model", e.target.value)}
                  className="w-full mt-1 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                >
                  {WHISPER_MODELS.map(m => (
                    <option key={m.value} value={m.value}>{m.label}</option>
                  ))}
                </select>
                <p className="text-[10px] text-muted-foreground/60 mt-1">Modelos maiores transcrevem melhor, mas demoram mais. Requer reinício do serviço de áudio para ter efeito.</p>
              </div>

              <div>
                <label htmlFor="settings-whisper-device" className="text-xs text-muted-foreground">Processamento</label>
                <p className={cn("text-sm mt-1", audioHealth?.gpu_available ? "text-emerald-500" : "text-muted-foreground")}>
                  {gpuScan}
                </p>
                <select
                  id="settings-whisper-device"
                  value={form.whisper_device ?? "auto"}
                  onChange={e => set("whisper_device", e.target.value)}
                  className="w-full mt-2 text-sm rounded-xl px-3 py-2 focus:outline-none bg-[#111111] border border-border text-foreground"
                >
                  {WHISPER_DEVICES.map(d => (
                    <option key={d.value} value={d.value}>{d.label}</option>
                  ))}
                </select>
                <p className="text-[10px] text-muted-foreground/60 mt-1">
                  Em “Auto” a GPU é usada quando disponível, com retorno automático para CPU em caso de falha.
                </p>
                {showGgmlDownloadNote && (
                  <p className="text-[10px] text-amber-500/80 mt-1">
                    O modelo para esta GPU será baixado na primeira transcrição (~540 MB para “medium”).
                  </p>
                )}
                {effectiveDevice && (
                  <p className="text-[10px] text-muted-foreground/60 mt-1">
                    Última transcrição: {effectiveDevice === "cpu" ? "CPU" : `GPU (${effectiveDevice === "vulkan" ? "Vulkan" : "CUDA"})`}
                  </p>
                )}
              </div>

            </div>
          )}

          {/* Aba Atalhos */}
          {activeTab === "atalhos" && (
            <div className="px-5 py-4 space-y-3">
              <div>
                <label className="text-xs text-muted-foreground">Atalho de gravação rápida</label>
                <HotkeyCapture
                  value={form.recording_hotkey ?? "ctrl+shift+r"}
                  onChange={handleHotkeyChange}
                />
                <p className="text-[10px] text-muted-foreground/60 mt-1">
                  Padrão: Ctrl+Shift+R — funciona com o app em segundo plano
                </p>
              </div>
            </div>
          )}
        </div>

        {/* footer */}
        <div className="px-5 py-4 flex items-center justify-between border-t border-border">
          {error ? <p role="alert" className="text-xs text-destructive">{error}</p> : <span />}
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={handleClose}>Cancelar</Button>
            <Button size="sm" onClick={handleSave} disabled={update.isPending} aria-busy={update.isPending}>
              {update.isPending ? "Salvando..." : "Salvar"}
            </Button>
          </div>
        </div>
    </Dialog>
  )
}
