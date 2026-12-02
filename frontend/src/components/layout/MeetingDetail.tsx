import { useState, useEffect, useRef } from "react"
import { Play, Square, RefreshCw, Wand2, Trash2, Volume2 } from "lucide-react"
import ReactMarkdown from "react-markdown"
import remarkGfm from "remark-gfm"
import {
  type MeetingDetail as MeetingDetailData,
  type Task,
  useMeeting, useUpdateMeeting, useStartRecording, useStopRecording,
  useReprocess, useGenerateSummary, useGenerateKeyPoints, useGenerateTasks,
  useUpdateTask, useRetranscribe,
} from "../../hooks/useMeeting"
import { AudioPlayer } from "../ui/AudioPlayer"
import { useDeleteMeeting } from "../../hooks/useMeetings"
import { useSettings } from "../../hooks/useSettings"
import { useAIConfigured } from "../../hooks/useAIConfigured"
import { useCardForMeeting, useCreateCard } from "../../hooks/useBoard"
import { Badge, type BadgeProps } from "../ui/badge"
import { Button } from "../ui/button"
import { Spinner } from "../ui/spinner"
import { cn } from "../../lib/utils"
import { highlightText } from "../../lib/highlight"
import { languageLabel } from "../../lib/language"

interface Props { meetingId: string | null; onDeleted?: () => void; highlightQuery?: string; onOpenSettings?: () => void }

type Tab = "transcript" | "summary" | "keypoints" | "tasks" | "notes"

function useSyncedDraft(serverValue: string): [string, (value: string) => void] {
  const [draft, setDraft] = useState<{ base: string; value: string } | null>(null)
  const value = draft?.base === serverValue ? draft.value : serverValue
  const update = (next: string) => setDraft({ base: serverValue, value: next })
  return [value, update]
}

function statusVariant(s: MeetingDetailData["status"]): NonNullable<BadgeProps["variant"]> {
  return s
}

export function MeetingDetail({ meetingId, onDeleted, highlightQuery, onOpenSettings }: Props) {
  const { data: meeting } = useMeeting(meetingId)
  const { data: settings } = useSettings()
  const { configured: aiConfigured, valid: aiValid } = useAIConfigured()
  const [tab, setTab] = useState<Tab>("transcript")
  const [playerOpen, setPlayerOpen] = useState(false)
  const retranscribe = useRetranscribe(meeting?.id ?? "")

  const generateSummary   = useGenerateSummary(meetingId ?? "")
  const generateKeyPoints = useGenerateKeyPoints(meetingId ?? "")
  const generateTasks     = useGenerateTasks(meetingId ?? "")

  useEffect(() => {
    if (
      meeting?.status === "completed" &&
      settings?.auto_generate === "true" &&
      aiConfigured &&
      !meeting.summary &&
      (!meeting.key_points || meeting.key_points.length === 0) &&
      (!meeting.tasks || meeting.tasks.length === 0) &&
      !generateSummary.isPending &&
      !generateKeyPoints.isPending &&
      !generateTasks.isPending
    ) {
      generateSummary.mutate()
      generateKeyPoints.mutate()
      generateTasks.mutate()
    }
  }, [
    meeting?.status,
    meeting?.id,
    meeting?.summary,
    meeting?.key_points,
    meeting?.tasks,
    settings?.auto_generate,
    aiConfigured,
    generateSummary,
    generateKeyPoints,
    generateTasks,
  ])

  const { data: existingCard } = useCardForMeeting(meetingId)
  const createCard = useCreateCard()
  const query = highlightQuery ?? ""

  if (!meetingId || !meeting) {
    return (
      <div className="flex-1 h-full flex items-center justify-center text-sm text-muted-foreground animate-fade-in">
        Selecione uma reunião
      </div>
    )
  }

  const tabLabels: Record<Tab, string> = {
    transcript: "Transcrição", summary: "Resumo", keypoints: "Pontos-chave", tasks: "Tarefas", notes: "Notas",
  }

  return (
    <div className="flex-1 h-full flex flex-col overflow-hidden animate-fade-in">
      <MeetingHeader meeting={meeting} onDeleted={onDeleted} highlightQuery={query} playerOpen={playerOpen} setPlayerOpen={setPlayerOpen} retranscribe={retranscribe} />
      {meeting.status === "failed" && meeting.error_message && (
        <div className="mx-4 mt-3 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">
          <span className="font-semibold">Erro: </span>{meeting.error_message}
        </div>
      )}
      {meeting.transcript && !aiConfigured && (
        <div className="mx-4 mt-3 rounded-lg border border-amber-500/30 bg-amber-500/10 px-4 py-3 text-sm text-amber-500 flex items-center justify-between gap-3">
          <span><span className="font-semibold">IA não configurada — </span>resumo, pontos-chave e tarefas não serão gerados.</span>
          {onOpenSettings && (
            <button onClick={onOpenSettings} className="underline whitespace-nowrap hover:opacity-80">Abrir Configurações</button>
          )}
        </div>
      )}
      {meeting.transcript && aiConfigured && aiValid === false && (
        <div className="mx-4 mt-3 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive flex items-center justify-between gap-3">
          <span>
            <span className="font-semibold">
              {settings?.ai_provider === "github-copilot" ? "GitHub Copilot desconectado — " : "Chave de IA inválida — "}
            </span>
            {settings?.ai_provider === "github-copilot" ? "conecte sua conta nas Configurações." : "verifique sua chave de API."}
          </span>
          {onOpenSettings && (
            <button onClick={onOpenSettings} className="underline whitespace-nowrap hover:opacity-80">Abrir Configurações</button>
          )}
        </div>
      )}
      {meetingId && !existingCard && meeting?.status === "completed" && (
        <div className="px-4 pb-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => createCard.mutate({ meeting_id: meetingId })}
            disabled={createCard.isPending}
          >
            Adicionar ao Board
          </Button>
        </div>
      )}
      {existingCard && (
        <div className="px-4 pb-2">
          <span className="text-xs text-muted-foreground bg-muted px-2 py-1 rounded-full">
            #{existingCard.number} · {existingCard.status}
          </span>
        </div>
      )}
      <div className="px-4 pt-3 pb-0 border-b border-border flex-shrink-0">
        <div className="flex gap-1">
          {(["transcript", "summary", "keypoints", "tasks", "notes"] as Tab[]).map(t => (
            <button
              key={t}
              onClick={() => setTab(t)}
              className={cn(
                "px-3 py-1.5 text-xs font-medium rounded-full transition-colors",
                tab === t
                  ? "bg-primary/20 text-primary"
                  : "text-muted-foreground hover:text-foreground hover:bg-accent"
              )}
            >
              {tabLabels[t]}
            </button>
          ))}
        </div>
      </div>
      <div className="flex-1 overflow-y-auto p-4">
        {tab === "transcript" && <TranscriptTab meeting={meeting} />}
        {tab === "summary" && <SummaryTab meeting={meeting} highlightQuery={query} />}
        {tab === "keypoints" && <KeyPointsTab meeting={meeting} highlightQuery={query} />}
        {tab === "tasks" && <TasksTab meeting={meeting} highlightQuery={query} />}
        {tab === "notes" && <NotesTab meeting={meeting} />}
      </div>
      {playerOpen && meeting.audio_path && meeting.id && (
        <AudioPlayer
          meetingId={meeting.id}
          meetingTitle={meeting.title}
          onClose={() => setPlayerOpen(false)}
        />
      )}
    </div>
  )
}

function MeetingHeader({ meeting, onDeleted, highlightQuery, playerOpen, setPlayerOpen, retranscribe }: { meeting: MeetingDetailData; onDeleted?: () => void; highlightQuery: string; playerOpen: boolean; setPlayerOpen: (fn: (o: boolean) => boolean) => void; retranscribe: { isPending: boolean; mutate: () => void } }) {
  const start = useStartRecording(meeting.id)
  const stop = useStopRecording(meeting.id)
  const reprocess = useReprocess(meeting.id)
  const deleteMeeting = useDeleteMeeting()
  const { configured: aiConfigured } = useAIConfigured()
  const [error, setError] = useState("")
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [showStopConfirm, setShowStopConfirm] = useState(false)
  const [keepAudio, setKeepAudio] = useState(false)

  async function handleStart() {
    try { await start.mutateAsync() } catch (e: unknown) { setError(e instanceof Error ? e.message : "Erro ao iniciar gravação") }
  }
  async function handleStop() {
    try {
      await stop.mutateAsync(keepAudio)
      setShowStopConfirm(false)
    } catch (e: unknown) { setError(e instanceof Error ? e.message : "Erro ao encerrar gravação") }
  }
  async function handleReprocess() {
    try { await reprocess.mutateAsync() } catch (e: unknown) { setError(e instanceof Error ? e.message : "Erro ao reprocessar reunião") }
  }
  async function handleDelete() {
    if (!confirmDelete) { setConfirmDelete(true); return }
    await deleteMeeting.mutateAsync(meeting.id)
    onDeleted?.()
  }

  return (
    <div className="px-4 py-3 border-b border-border flex-shrink-0">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-semibold truncate" dangerouslySetInnerHTML={{ __html: highlightText(meeting.title, highlightQuery) }} />
        <div className="flex items-center gap-1.5 flex-shrink-0">
          <Badge variant={statusVariant(meeting.status)}>{meeting.status}</Badge>
          {meeting.language && (
            <Badge variant="secondary">{languageLabel(meeting.language)}</Badge>
          )}
          {meeting.audio_path && (
            <button
              className={cn("inline-flex items-center justify-center rounded-md h-8 w-8 hover:bg-muted transition-colors", playerOpen && "text-primary")}
              title="Reproduzir áudio da reunião"
              onClick={() => setPlayerOpen(o => !o)}
            >
              <Volume2 className="h-4 w-4" />
            </button>
          )}
          <button
            onClick={handleDelete}
            title={confirmDelete ? "Clique novamente para confirmar" : "Excluir reunião"}
            className={cn(
              "p-1 rounded transition-colors",
              confirmDelete
                ? "text-destructive bg-destructive/20"
                : "text-muted-foreground hover:text-destructive hover:bg-destructive/10"
            )}
          >
            <Trash2 size={14} />
          </button>
        </div>
      </div>
      {error && <p className="text-xs text-destructive mt-1">{error}</p>}
      <div className="flex gap-2 mt-2">
        {(meeting.status === "pending" || meeting.status === "failed") && (
          <Button size="sm" onClick={handleStart} disabled={start.isPending}>
            {start.isPending ? <Spinner size={14} className="mr-1.5" /> : <Play size={14} className="mr-1" />}
            Start
          </Button>
        )}
        {meeting.status === "recording" && !showStopConfirm && (
          <Button size="sm" variant="destructive" onClick={() => setShowStopConfirm(true)}>
            <Square size={14} className="mr-1" />
            Stop
          </Button>
        )}
        {meeting.status === "recording" && showStopConfirm && (
          <div className="flex items-center gap-2 rounded-lg border border-border bg-card px-3 py-1.5">
            <label className="flex items-center gap-1.5 cursor-pointer text-xs select-none">
              <button
                type="button"
                role="switch"
                aria-checked={keepAudio}
                onClick={() => setKeepAudio(v => !v)}
                className={cn(
                  "relative inline-flex h-4 w-7 flex-shrink-0 rounded-full transition-colors",
                  keepAudio ? "bg-primary" : "bg-muted"
                )}
              >
                <span className={cn(
                  "absolute top-0.5 h-3 w-3 rounded-full bg-white shadow transition-transform",
                  keepAudio ? "translate-x-3.5" : "translate-x-0.5"
                )} />
              </button>
              Guardar áudio
            </label>
            <Button size="sm" variant="destructive" onClick={handleStop} disabled={stop.isPending}>
              {stop.isPending ? <Spinner size={14} className="mr-1" /> : null}
              Parar
            </Button>
            <button
              className="text-xs text-muted-foreground hover:text-foreground transition-colors"
              onClick={() => setShowStopConfirm(false)}
            >
              Cancelar
            </button>
          </div>
        )}
        {(meeting.status === "failed" || meeting.status === "completed") && meeting.transcript && (
          <Button
            size="sm"
            variant="outline"
            onClick={handleReprocess}
            disabled={reprocess.isPending || !aiConfigured}
            title={!aiConfigured ? "Configure a IA em Configurações → IA para reprocessar" : undefined}
          >
            {reprocess.isPending ? <Spinner size={14} className="mr-1.5" /> : <RefreshCw size={14} className="mr-1" />}
            Reprocessar
          </Button>
        )}
        {meeting.status === "failed" && meeting.audio_path && (
          <button
            disabled={retranscribe.isPending}
            onClick={() => retranscribe.mutate()}
            className="inline-flex items-center gap-1.5 rounded-md border border-input bg-background px-3 py-1.5 text-sm font-medium hover:bg-muted disabled:opacity-50 transition-colors"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            Tentar transcrever novamente
          </button>
        )}
      </div>
    </div>
  )
}

function TranscriptTab({ meeting }: { meeting: MeetingDetailData }) {
  const update = useUpdateMeeting(meeting.id)
  const [value, setValue] = useSyncedDraft(meeting.transcript ?? "")
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const locked = meeting.status === "recording" || meeting.status === "transcribing" || meeting.status === "processing"

  useEffect(() => {
    if (locked && timer.current) {
      clearTimeout(timer.current)
      timer.current = null
    }
  }, [locked])

  function handleChange(v: string) {
    setValue(v)
    if (timer.current) clearTimeout(timer.current)
    timer.current = setTimeout(() => update.mutate({ ...meeting, transcript: v }), 1000)
  }

  return (
    <div className="h-full">
      {locked && <p className="text-xs text-muted-foreground mb-2">A transcrição fica bloqueada enquanto a reunião está sendo processada.</p>}
      <textarea
        value={value}
        onChange={e => handleChange(e.target.value)}
        disabled={locked}
        placeholder="Nenhuma transcrição ainda..."
        className="w-full h-full min-h-[300px] text-sm rounded-xl p-3 resize-none focus:outline-none focus:ring-1 focus:ring-primary bg-muted/40 border border-border disabled:opacity-70"
      />
      {update.isError && <p className="text-xs text-destructive mt-2">{(update.error as Error).message}</p>}
    </div>
  )
}

function SummaryTab({ meeting, highlightQuery }: { meeting: MeetingDetailData; highlightQuery: string }) {
  const generate = useGenerateSummary(meeting.id)
  const { configured } = useAIConfigured()
  const meetingBusy = meeting.status === "recording" || meeting.status === "transcribing" || meeting.status === "processing"
  return (
    <div>
      <div className="flex justify-end mb-3">
        <Button
          size="sm"
          onClick={() => generate.mutate()}
          disabled={meetingBusy || generate.isPending || !meeting.transcript || !configured}
          title={!configured ? "Configure a IA em Configurações → IA para gerar" : undefined}
        >
          {generate.isPending ? <Spinner size={14} className="mr-1.5" /> : <Wand2 size={14} className="mr-1" />}
          {generate.isPending ? "Gerando..." : "Gerar resumo"}
        </Button>
      </div>
      {meeting.summary ? (
        <p className="text-sm leading-relaxed whitespace-pre-wrap" dangerouslySetInnerHTML={{ __html: highlightText(meeting.summary.content ?? "", highlightQuery) }} />
      ) : (
        <p className="text-sm text-muted-foreground">Nenhum resumo ainda.</p>
      )}
      {generate.isError && <p className="text-xs text-destructive mt-2">{(generate.error as Error).message}</p>}
    </div>
  )
}

function KeyPointsTab({ meeting, highlightQuery }: { meeting: MeetingDetailData; highlightQuery: string }) {
  const generate = useGenerateKeyPoints(meeting.id)
  const { configured } = useAIConfigured()
  const meetingBusy = meeting.status === "recording" || meeting.status === "transcribing" || meeting.status === "processing"
  return (
    <div>
      <div className="flex justify-end mb-3">
        <Button
          size="sm"
          onClick={() => generate.mutate()}
          disabled={meetingBusy || generate.isPending || !meeting.transcript || !configured}
          title={!configured ? "Configure a IA em Configurações → IA para gerar" : undefined}
        >
          {generate.isPending ? <Spinner size={14} className="mr-1.5" /> : <Wand2 size={14} className="mr-1" />}
          {generate.isPending ? "Gerando..." : "Gerar pontos"}
        </Button>
      </div>
      {generate.isError && <p className="text-xs text-destructive mb-2">{(generate.error as Error).message}</p>}
      {meeting.key_points.length === 0 ? (
        <p className="text-sm text-muted-foreground">Nenhum ponto-chave ainda.</p>
      ) : (
        <ol className="space-y-2">
          {meeting.key_points.map((kp, i) => (
            <li key={kp.id} className="flex gap-2 text-sm">
              <span className="text-muted-foreground w-5 flex-shrink-0">{i + 1}.</span>
              <span dangerouslySetInnerHTML={{ __html: highlightText(kp.content, highlightQuery) }} />
            </li>
          ))}
        </ol>
      )}
    </div>
  )
}

function TasksTab({ meeting, highlightQuery }: { meeting: MeetingDetailData; highlightQuery: string }) {
  const generate = useGenerateTasks(meeting.id)
  const { configured } = useAIConfigured()
  const meetingBusy = meeting.status === "recording" || meeting.status === "transcribing" || meeting.status === "processing"
  return (
    <div>
      <div className="flex justify-end mb-3">
        <Button
          size="sm"
          onClick={() => generate.mutate()}
          disabled={meetingBusy || generate.isPending || !meeting.transcript || !configured}
          title={!configured ? "Configure a IA em Configurações → IA para gerar" : undefined}
        >
          {generate.isPending ? <Spinner size={14} className="mr-1.5" /> : <Wand2 size={14} className="mr-1" />}
          {generate.isPending ? "Gerando..." : "Gerar tarefas"}
        </Button>
      </div>
      {generate.isError && <p className="text-xs text-destructive mb-2">{(generate.error as Error).message}</p>}
      {meeting.tasks.length === 0 ? (
        <p className="text-sm text-muted-foreground">Nenhuma tarefa ainda.</p>
      ) : (
        <ul className="space-y-2">
          {meeting.tasks.map(task => (
            <TaskItem key={task.id} task={task} meetingId={meeting.id} highlightQuery={highlightQuery} locked={meetingBusy} />
          ))}
        </ul>
      )}
    </div>
  )
}

function TaskItem({ task, meetingId, highlightQuery, locked }: { task: Task; meetingId: string; highlightQuery: string; locked: boolean }) {
  const update = useUpdateTask(meetingId, task.id)
  return (
    <li>
      <div className="flex items-start gap-2 text-sm">
        <input
          type="checkbox"
          checked={task.completed}
          onChange={e => update.mutate({ ...task, completed: e.target.checked })}
          disabled={locked}
          className="mt-0.5"
        />
        <div className={cn("flex-1", task.completed && "line-through text-muted-foreground")}>
          <span dangerouslySetInnerHTML={{ __html: highlightText(task.description, highlightQuery) }} />
          {task.assignee && <span className="ml-2 text-xs text-muted-foreground">@{task.assignee}</span>}
        </div>
      </div>
      {update.isError && <p className="ml-6 text-xs text-destructive">{(update.error as Error).message}</p>}
    </li>
  )
}

type NotesMode = "edit" | "preview"

function NotesTab({ meeting }: { meeting: MeetingDetailData }) {
  const update = useUpdateMeeting(meeting.id)
  const [value, setValue] = useSyncedDraft(meeting.notes ?? "")
  const [mode, setMode] = useState<NotesMode>("edit")
  const [showToolbar, setShowToolbar] = useState(true)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const locked = meeting.status === "transcribing" || meeting.status === "processing"

  useEffect(() => {
    if (locked && timer.current) {
      clearTimeout(timer.current)
      timer.current = null
    }
  }, [locked])

  function handleChange(v: string) {
    setValue(v)
    if (timer.current) clearTimeout(timer.current)
    timer.current = setTimeout(() => update.mutate({ ...meeting, notes: v }), 1000)
  }

  function insertMarkdown(before: string, after = "", placeholder = "texto") {
    const el = textareaRef.current
    if (!el) return
    const start = el.selectionStart
    const end = el.selectionEnd
    const selected = value.slice(start, end) || placeholder
    const newVal = value.slice(0, start) + before + selected + after + value.slice(end)
    handleChange(newVal)
    setTimeout(() => {
      el.focus()
      el.setSelectionRange(start + before.length, start + before.length + selected.length)
    }, 0)
  }

  return (
    <div className="flex flex-col h-full gap-2">
      <div className="flex items-center justify-between flex-shrink-0">
        <button
          onClick={() => setShowToolbar(v => !v)}
          className="text-xs text-muted-foreground hover:text-foreground transition-colors"
        >
          {showToolbar ? "Ocultar toolbar" : "Mostrar toolbar"}
        </button>
        <div className="flex rounded-lg overflow-hidden border border-border">
          {(["edit", "preview"] as NotesMode[]).map(m => (
            <button
              key={m}
              onClick={() => setMode(m)}
              className={cn(
                "px-3 py-1 text-xs font-medium transition-colors",
                mode === m ? "bg-primary/20 text-primary" : "text-muted-foreground hover:bg-accent"
              )}
            >
              {m === "edit" ? "Editar" : "Preview"}
            </button>
          ))}
        </div>
      </div>

      {showToolbar && mode === "edit" && (
        <div className="flex gap-1 flex-wrap p-2 rounded-lg bg-muted/40 border border-border flex-shrink-0">
          <button title="Bold" onClick={() => insertMarkdown("**", "**", "negrito")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">B</button>
          <button title="Italic" onClick={() => insertMarkdown("*", "*", "itálico")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">I</button>
          <button title="Heading 1" onClick={() => insertMarkdown("# ", "", "Título")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">H1</button>
          <button title="Heading 2" onClick={() => insertMarkdown("## ", "", "Subtítulo")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">H2</button>
          <span className="w-px h-5 bg-border mx-1 self-center" />
          <button title="Bullet list" onClick={() => insertMarkdown("- ", "", "item")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">•</button>
          <button title="Ordered list" onClick={() => insertMarkdown("1. ", "", "item")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">1.</button>
          <button title="Inline code" onClick={() => insertMarkdown("`", "`", "código")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">`</button>
          <button title="Code block" onClick={() => insertMarkdown("```\n", "\n```", "código")} disabled={locked} className="px-2 py-1 text-xs font-mono rounded hover:bg-accent text-muted-foreground hover:text-foreground transition-colors">```</button>
        </div>
      )}

      {mode === "edit" ? (
        <textarea
          ref={textareaRef}
          value={value}
          onChange={e => handleChange(e.target.value)}
          disabled={locked}
          placeholder="Escreva suas notas em Markdown..."
          className="flex-1 min-h-[200px] text-sm rounded-xl p-3 resize-none focus:outline-none focus:ring-1 focus:ring-primary bg-muted/40 border border-border font-mono disabled:opacity-70"
        />
      ) : (
        <div className="flex-1 overflow-y-auto rounded-xl p-4 bg-muted/40 border border-border prose prose-invert prose-sm max-w-none">
          {value
            ? <ReactMarkdown remarkPlugins={[remarkGfm]}>{value}</ReactMarkdown>
            : <p className="text-muted-foreground text-sm">Nenhuma nota ainda.</p>
          }
        </div>
      )}
    </div>
  )
}
