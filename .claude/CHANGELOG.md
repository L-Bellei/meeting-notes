# Changelog de Sessões

---

## [2026-11-24] Adicionar seleção de modelo GitHub Copilot

Configurações agora oferece o modelo Auto ou os modelos disponíveis na conta Copilot, carregados
após consentimento salvo e autenticação local. O modelo selecionado é persistido e usado em todas
as operações Copilot; falhas ao consultar a lista são exibidas com retry, e seleções antigas são
preservadas sem fallback silencioso.

**Verificação:** `go test ./...`, 9 testes do SettingsModal, lint e build frontend passaram.
O detector de qualidade da UI e `git diff --check` passaram. A validação visual no app desktop
ficou pendente a pedido do usuário; não tentei fechar o app nem reconstruir o executável.
Spec/plano em `docs/superpowers/`.

---

## [2026-11-08] Implementar provedor GitHub Copilot

Adicionado GitHub Copilot como opção de IA por assinatura, com SDK Go, CLI Windows x64 pinado e
empacotado junto à licença, login em console visível, status local e teste explícito. A UI exige
consentimento de envio/tratamento de dados e o backend bloqueia geração sem ele. Sessões não
habilitam ferramentas, store ou telemetry; tokens GitHub do ambiente não são herdados.

**Verificação:** `go test ./...`, testes focados do SettingsModal, ESLint, build frontend,
download/checksum/licença do CLI, teste do guard NSIS e `build.ps1 -PreflightOnly` passaram.
`build.ps1` falhou ao tentar limpar `meeting-notes-dev.exe`, bloqueado pelo processo PID 42588;
nenhum instalador foi coletado nem publicado. Login e geração real aguardam validação desktop
após fechamento do processo e consentimento do usuário.

---

## [2026-11-07] Implementar provedor Google Gemini API

Google Gemini API agora pode ser selecionada ao lado do Claude Code. A integração usa cliente
HTTP Go, migration aditiva 023, validação local de consentimento, teste de conexão explícito,
proteção da chave e registro do provedor/modelo no resumo. Configurações exige aceite de dados
para o modelo Free e confirmação de cobrança para modelos pagos/customizados.

**Verificação:** `go test ./...`, 14 testes frontend, ESLint, build frontend e
`git diff --check` passaram. O build frontend mantém o aviso de chunk acima de 500 kB. Nenhuma
chamada real foi feita; o smoke Free com projeto sem billing e texto sintético permanece
pendente de autorização separada. Spec/plano em `docs/superpowers/`.

---

## [2026-11-07] Publicar a release v2.11.0

PR #59 foi mergeado em `master` (`8d82b4a`), a tag `v2.11.0` criada e a release publicada com
o instalador `meeting-notes-2.11.0-windows-amd64-installer.exe` (648,6 MB; SHA-256
`65E4C7E03BF17922B6CA2938984F201A3B4ED87E0D56FEFD5A3BBAE3F3DDD541`).

**Verificação:** `build.ps1` passou nos testes Go, no smoke test de `whisper-cli.exe` e no
`/health` HTTP 200 do audio-service empacotado (43 s). O instalador reporta
FileVersion/ProductVersion `2.11.0`. Também passaram 99 testes Python, lint, 11 testes e build
frontend e `git diff --check`. Wails CLI 2.17.1 avisou que o runtime declarado é 2.12.0; a
compilação foi bem-sucedida. A release está publicada em
https://github.com/L-Bellei/meeting-notes/releases/tag/v2.11.0.

---

## [2026-11-06] Reorganizar temas por teclado

Temas movíveis na Sidebar agora têm um handle de arraste dedicado, acessível por teclado e
anunciado em português. As setas para cima/baixo percorrem a raiz e temas de primeiro nível;
Espaço/Enter iniciam e soltam, Tab solta e Escape cancela. Temas com subcategorias continuam
indisponíveis para reparent. O arraste com ponteiro, endpoint e regras de hierarquia não mudaram.

**Verificação:** 4 testes focados e 11 testes frontend passaram; ESLint e build passaram.
O build ainda avisa que o chunk JavaScript excede 500 kB. `git diff --check` passou. Nenhum
commit ou release foi criado. Spec e plano em `docs/superpowers/`.

---

## [2026-11-05] Proteger instalação e desinstalação NSIS

O template NSIS deixou de executar `taskkill /F`. Antes de atualizar, instalar ou desinstalar,
o script verifica o executável configurado, `meeting-notes.exe` e `audio-service.exe`. Se algum
estiver em execução (ou se a consulta falhar), a operação aborta sem substituir/remover arquivos;
no modo interativo, orienta a fechar o app manualmente. A checagem é repetida antes das seções
de escrita/remoção para reduzir a janela de corrida.

**Verificação:** teste de integração compilou um harness NSIS temporário e confirmou execução
normal sem processos; cada um dos três nomes bloqueou instalação e desinstalação silenciosas,
com processo preservado e sem executar as seções de escrita/remoção. O harness também confirmou
código não zero no instalador e no uninstaller executado com `_?=`. O script de produção passou
em `makensis /PPO`.
Não foi gerado instalador de release nem commit. Spec e plano em `docs/superpowers/`.

---

## [2026-11-05] Corrigir vulnerabilidades nas dependências de teste

`npm audit` identificou duas vulnerabilidades críticas em dependências transitivas do Vitest
(`tinypool` e `@vitest/mocker`) e uma moderada no `@vitest/mocker`, todas restritas às
dependências de desenvolvimento. A auditoria de produção não encontrou vulnerabilidades.
Com aprovação do usuário, Vitest foi atualizado de 3.2.x para 5.1.0, resolvendo os três avisos.

**Verificação:** `npm audit` e `npm audit --omit=dev` reportam zero vulnerabilidades; os 7
testes de UI e o build frontend passaram. O build continua emitindo o aviso de chunk >500 kB.

---

## [2026-11-05] Zerar lint do frontend

ESLint passou sem erros ou warnings, mantendo as regras ativas. Bindings Wails gerados foram
excluídos do lint; helpers de tasks foram extraídos; componentes passaram a derivar drafts e
estados de carregamento dos dados de entrada e consultas, e receberam tipagem explícita em vez
de `any`. Leitura de refs durante render e sincronizações de estado em effects foram removidas.

**Verificação:** `npm --prefix frontend run lint`, `npm --prefix frontend test` (7 testes),
`npm --prefix frontend run build` e `git diff --check` passaram. O build ainda avisa que o chunk
JavaScript excede 500 kB. Nenhuma alteração foi commitada.

---

## [2026-11-04] Etapa 5 — resiliência e acessibilidade do frontend

Criado um diálogo compartilhado com semântica ARIA, foco inicial, ciclo de teclado, Escape e
restauração do foco; os oito diálogos do app foram migrados sem alterar quais aceitam fechamento
por backdrop. A confirmação de exclusão de coluna passou a ser inline. Busca e detalhe de card
agora mostram falha recuperável, incluindo retry no card; o estado de inicialização é anunciado
por tecnologia assistiva. Campos, botões e toggles receberam nomes acessíveis e o documento agora
declara `pt-BR` e Meeting Notes. Adicionada infraestrutura Vitest/jsdom/Testing Library.

**Verificação:** 7 testes de UI e build frontend passaram; `git diff --check` passou. ESLint ainda
falha com 39 erros e 1 warning no conjunto de 64 arquivos, incluindo violações existentes fora
desta etapa. Build mantém o aviso de chunk acima de 500 kB. `npm install` reportou 3
vulnerabilidades (1 moderada, 2 críticas), não investigadas. Nenhuma build de release foi feita.
Spec e plano em `docs/superpowers/`.

---

## [2026-11-04] Etapa 4 — build Windows reproduzível

`build.ps1 -PreflightOnly` agora verifica ferramentas e assets sem compilar, reconhece
NSIS no diretório padrão e deixa o `wails.json` intacto. A ausência do bundle PyInstaller
ou do whisper.cpp aborta antes dos testes/builds com instruções para regenerar usando os
recursos existentes. O build executa `whisper-cli.exe --help` após copiar o bundle e exige
HTTP 200 em `/health` antes de gerar qualquer artefato. `-NoNSIS` agora significa ZIP
portátil completo com app + audio-service, e a coleta valida conteúdo e tamanho antes de
mover um artefato temporário ao nome final.

**Verificação:** reproduções antes da correção mostraram o falso negativo do NSIS e uma
build simulada que aceitava executável vazio sem áudio. Depois: preflight padrão passou
encontrando NSIS fora do `PATH`; preflight sem bundle falhou sem criar `dist/` ou alterar
`wails.json`; estrutura do ZIP foi verificada em temporário. `go test ./...`, `go vet
./...` e pytest (99 testes) passaram. Não foi gerado instalador nem publicada release.
Spec e plano em `docs/superpowers/`. Etapa 5 é a próxima.

---

## [2026-11-04] Etapa 3 — lifecycle de tasks e indexação

Substituição de tasks geradas passou a ser atômica. Migration 022 mantém o FTS derivado das tabelas
canônicas via triggers transacionais e reconstrói o índice existente; meeting, summary, key point e
task só são persistidos se a atualização da busca também tiver sucesso. Removidas atualizações
best-effort que ignoravam erros e removida a API de escrita direta do FTS.

**Verificação:** testes de regressão reproduziram perda de tasks e divergência de busca antes das
correções; `go test ./...` e `go vet ./...` passaram.

---

## [2026-11-04] Etapa 2 — migrations e ciclo de vida do áudio

Runner aplica cada migration e grava seu registro de forma atômica; teste de falha confirma
rollback e repetição bem-sucedida. A migration aditiva 021 persiste o UUID da gravação, usado na
recuperação após reinício; o audio-service também tenta finalizar gravações durante o shutdown e
preserva o estado do gravador quando `stop()` falha. A limpeza passou a limpar a referência no
banco antes de remover o WAV, evitando referências quebradas se a persistência falhar.

Arquivos desconhecidos ou inválidos permanecem preservados e não são associados automaticamente.
**Verificação:** `go test ./...`, `go vet ./...` e pytest completo do audio-service (99 testes)
passaram. Etapa 3 não iniciada. Spec e plano em `docs/superpowers/`.

---

## [2026-11-04] Etapa 1 — consistência do pipeline de reuniões

Auditoria reproduzível confirmou duplicação de reprocessamento e perda de alterações recentes por
persistência de snapshot obsoleto. Implementados coordenador de operações por reunião, transições
atômicas, persistência de campos específicos, bloqueios HTTP/UI para operações conflitantes e
encerramento cancelável com espera dos workers e recuperação de áudio. Mutações manuais dos
resultados gerados também conflitam durante o processamento; a indexação de busca não deixa mais
goroutines sem controle no encerramento.

**Verificação:** `go test ./...` passou; `npm run build` passou, com apenas o aviso de tamanho de
chunk. Não avançou para outras etapas. Spec e plano em `docs/superpowers/`.

---

## [2026-11-04] Release v2.10.1 — segurança da API local

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.10.1 · **Merge:** PR #58 (`e145e41`; fix `70e17cf`)
**Instalador:** `meeting-notes-2.10.1-windows-amd64-installer.exe`, **648,6 MB**.

Corrigido o controle de acesso à API local com validação da origem das requisições. A release
foi gerada pelo caminho canônico `build.ps1`; os testes Go passaram e o `audio-service.exe`
empacotado respondeu HTTP 200 em `/health` no smoke test (28s) antes da geração NSIS.

**O que bloqueou e resolveu a build:** Go 1.27.0 com o Wails CLI 2.12.0 (`x/tools` 0.30.0)
falhava na geração de bindings com `package "context" without types`, embora o pacote desktop
compilasse com `go test`. Recompilar o CLI antigo não resolveu. O Wails CLI 2.17.1 (`x/tools`
0.49.0) gerou os bindings e compilou o app; foi atualizado na máquina de build. O runtime Wails
do projeto permaneceu em 2.12.0 (o CLI avisa sobre a diferença, mas a build completa passou).

**Etapa seguinte:** Etapa 1 do roadmap ainda não iniciada: `docs/engineering-improvements-roadmap.md`
não está presente em `master`. Não inferir o escopo; obter/restaurar o arquivo antes do brainstorm.

---

## [2026-08-30] Release v2.10.0 — transcrição em GPU AMD/Intel via whisper.cpp/Vulkan

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.10.0 · **Merge:** PR #56 (`455893c`)
**Instalador:** `meeting-notes-2.10.0-windows-amd64-installer.exe`, **648 MB** (+17 MB vs v2.9.0).
**Plano Superpowers:** `docs/superpowers/plans/2026-08-30-vulkan-transcription.md` (10 tasks, Subagent-Driven Development)
**Spec:** `docs/superpowers/specs/2026-08-30-amd-gpu-vulkan-transcription-design.md` (com resultado do spike registrado)

whisper.cpp/Vulkan entra como **segundo motor de inferência** para GPU não-NVIDIA (AMD/Intel);
faster-whisper/CUDA permanece o caminho NVIDIA. Fachada com cadeia por chamada `cuda → vulkan →
cpu` sem estado pegajoso; seletor segue Auto/GPU/CPU (backend é escolha interna); migration 020
converte `cuda→gpu`; modelo GGML q5 baixado sob demanda. Detalhes de arquitetura no plano/spec —
não duplicados aqui. Decisão transversal em DECISIONS 2026-08-30.

**O que a execução ensinou (registrado para não repetir):**
- **Release oficial do whisper.cpp não tem build Vulkan p/ Windows** — o binário é compilado
  localmente (`fetch-whispercpp.ps1`, pin `b4938`); a máquina de build ganhou CMake + VS Build
  Tools 2022 + Vulkan SDK via winget (escolha do usuário, em vez de GitHub Actions).
- **Teste dependente do host**: com o binário em `vendor/` e o GGML no cache HF (efeitos
  colaterais de tasks anteriores), testes que construíam `Transcriber` sem patch de
  `find_whispercli` passaram a falhar — a suíte só é hermética se TODO site de construção
  isolar o backend (`49f0d1d`, 9 sites). Pegadinha silenciosa: os testes passavam ANTES do
  binário existir.
- **Paralelismo de SDD com arquivos disjuntos funcionou** (Python ∥ Go ∥ frontend, reviews em
  paralelo com implementers): nenhum conflito de índice; pacotes de review por range continuaram
  válidos porque nenhum fix round intercalou de fato.
- **`gofmt -l` é insatisfazível neste checkout** (CRLF repo-wide, pré-existente) — os gates reais
  são `go vet`/`go build`/`go test`.
- **Prova real do spike antes do resto** pagou: flags, JSON e sample rate confirmados no CLI real
  (169s→34,8s na RTX 2050) antes de qualquer código depender do contrato.
- Review final (Fable) achou 1 Important real: `subprocess.run` sem `timeout` no backend Vulkan
  (driver hang penduraria a thread por 4h e vazaria o filho) — corrigido na fix wave (`e18a15a`).

**Verificação:** pytest 95/95 (~2s); `go vet`+`go test ./...` verdes; `tsc`+build limpos; smoke
do bundle empacotado transcrevendo via Vulkan de ponta a ponta; **homologação por tester externo**
com o instalador 2.10.0 antes do merge. Débitos novos no BACKLOG: homologação em AMD real,
download do GGML sem progresso, drift de tipo null→`""` no health.

---

## [2026-08-29] Release v2.9.0 — transcrição em GPU (scan da máquina, device por chamada)

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.9.0 · **Merges:** PR #53 (`57cf273`) + PR #54 (`7d5d872`, bump)
**Instalador:** `meeting-notes-2.9.0-windows-amd64-installer.exe`, **631,3 MB**.
**Plano Superpowers:** `docs/superpowers/plans/2026-08-29-gpu-cpu-transcription.md` (9 tasks, Subagent-Driven Development)
**Spec:** `docs/superpowers/specs/2026-08-29-gpu-cpu-transcription-design.md` (com o resultado do experimento de corte registrado)

Seletor Auto/GPU/CPU nas Configurações com scan da máquina; `whisper_device` por transcrição;
fallback GPU→CPU por chamada sem estado pegajoso; timeout do `/transcribe` 60min→4h; log do
audio-service empacotado em `%LOCALAPPDATA%\meeting-notes\audio-service.log`; CUDA embarcada no
instalador com poda validada (bundle 1,85→1,07 GB). Detalhes de arquitetura no plano/spec.

**O que a execução ensinou (registrado para não repetir):**
- **Dois defeitos do plano no filtro de poda do `.spec`**: o `collect_all` devolve tuplas de 2 (não
  o TOC de 3), e os hooks do `pyinstaller-hooks-contrib` re-coletam `nvidia.*` durante a Analysis —
  o filtro só funciona **pós-Analysis** (`a.binaries`/`a.datas`). Custou dois rebuilds.
- **Estimativa de instalador furada**: a razão de compressão 0,27 medida em amostra de cudnn
  projetava ~390 MB; a cublas comprime muito pior e o real foi 631 MB (dentro do envelope de
  ~610 MB da decisão original). Lição: projetar compressão por biblioteca, não por amostra única.
- **Corrida push→merge**: o `gh pr merge --delete-branch` do PR #53 pegou o head anterior ao push
  do bump; o bump entrou pelo PR #54. Conferir a versão em `HEAD` pós-merge.
- **Experimento de corte com áudio TTS** (nenhuma gravação real na máquina): 240s de fala sintética,
  baseline 24s vs podado 23s em CUDA, mesmos 2876 chars, zero fallback.
- **Episódio pós-release (não-bug):** ícone "W" no Menu Iniciar/barra com o exe correto — cache de
  ícones do Windows; resolvido limpando `iconcache_*.db` + restart do Explorer.

**Verificação:** `go vet`+`go test ./...` verdes; pytest 49/49 (~2s); `tsc`+build limpos; smoke do
bundle CUDA no `build.ps1` OK (41s); homologação do usuário na janela nativa (GPU via Auto, CPU
forçado, status do device efetivo).

---
## [2026-08-29] Release v2.8.1 — ícones do produto restaurados

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.8.1 · **Merge:** PR #51 (`40c997e`)
**Instalador:** `meeting-notes-2.8.1-windows-amd64-installer.exe`, 138,4 MB.

Desde a v2.6.0 o exe, a barra de tarefas e o instalador exibiam o logo default do Wails ("W"):
`appicon.png` e `windows/icon.ico` estavam **gitignorados como artefatos**, foram perdidos na
limpeza de ~2026-08-20 (a mesma do spec do PyInstaller) e o `wails build` os regenerou como
placeholder. Só o tray sobreviveu (usa `cmd/desktop/assets/tray.ico`, rastreado). Ícones
regenerados do `frontend/src/assets/iconv2.png` (500px): appicon 512px e `icon.ico`
multirresolução (16–256px, entradas PNG). Os dois agora são **rastreados**, com o porquê comentado
no `.gitignore` (ver DECISIONS 2026-08-29). Verificação: ícone extraído do exe compilado e
conferido visualmente antes do PR.

---

## [2026-08-29] Release v2.8.0 — IA pela assinatura Claude (provider único)

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.8.0 · **Merge:** PR #50 (`24f4e38`)
**Instalador:** `meeting-notes-2.8.0-windows-amd64-installer.exe`, 138,3 MB (menor: SDKs de API fora do binário).
**Plano Superpowers:** `docs/superpowers/plans/2026-08-29-claude-code-provider.md` (7 tasks, Subagent-Driven Development)
**Spec:** `docs/superpowers/specs/2026-08-29-claude-code-provider-design.md`

Resumo/pontos-chave/tasks passam a sair da **assinatura Claude (Pro/Max)** via Claude Code
headless (`claude -p --output-format json`, prompt via stdin, token de `claude setup-token`);
os providers anthropic/openai por API key foram **removidos** (decisão do usuário: "substituir
tudo"). Migration 018 apaga as chaves antigas (irreversível). Detalhes de arquitetura no plano/spec
— não duplicados aqui.

**O que a execução mudou em relação ao plano (rulings do controller, todos no git):**
- **Spike de TTY (Task 1) reformulou o login:** `claude setup-token` trava sem TTY (nem abre o
  browser com stdio redirecionado), então a captura automática do token foi descartada — o botão
  "Conectar com Claude" abre um console visível e o usuário cola o token no app.
- **Modelos "direto do Claude" não têm caminho oficial** com credencial de subscription (sem
  `claude models list`; `/v1/models` recusa o token por ToS) — pedido do usuário resolvido com
  aliases (padrão/haiku/sonnet/opus) + campo livre "Outro…"; `claude_code_model` é texto livre.
- Ordem T5↔T4 invertida (whitelist antes do handler de login); `pickWritable` no frontend filtra o
  PUT porque a linha legada `ai_provider` fica no banco como registro, fora da whitelist.
- Defeito de rota achado ao validar o venv: `faster-whisper` importa `requests` sem declarar e o
  `huggingface_hub` 1.x não o traz mais → pin `huggingface_hub<1.0`.

**Verificação:** `go vet` + `go test ./...` verdes (runner fake — nenhum teste toca o CLI real);
`tsc` + `npm run build` limpos; **teste manual do usuário na janela nativa** (conectar → autorizar
→ colar token → testar conexão → gerar resumo) aprovado antes do merge. Reviews por task com fix
rounds (T5: regressão de default em testes de outros pacotes; T6: invalidações órfãs) e revisão
final whole-branch pelo controlador.

---

## [2026-08-28] Release v2.7.1 — hotfix: audio-service morto no boot

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.7.1 · **Merge:** PR #49 (`9b88f15`)
**Instalador:** `meeting-notes-2.7.1-windows-amd64-installer.exe`, 141 MB.

O `audio-service.exe` empacotado das **v2.6.0 e v2.7.0 nunca subiu** — gravação morta em toda
instalação dessas versões, sem ninguém notar porque a verificação de release era por tamanho de
instalador. Dois defeitos independentes na receita do bundle, diagnosticados por systematic
debugging (reprodução local + inspeção do archive congelado):
1. Bundle gerado com o **Python global** (uvicorn 0.46, sem extras de `uvicorn[standard]`) em vez
   do `.venv` pinado — com `console=False` no spec recriado, `sys.stdout` é `None` e o uvicorn
   morre em `isatty()` ("Unable to configure formatter 'default'").
2. **Pins podres**: `uvicorn[standard]==0.32.0` sem teto de `websockets` → o atual removeu
   `websockets.legacy` ("No module named 'websockets.legacy'", o crash visto na outra máquina do
   usuário).

Correções: pins `websockets==13.1` (+ depois `huggingface_hub<1.0`), `console=True` no spec (o Go
lança com `CREATE_NO_WINDOW`) + `use_colors=False` no `run.py`, CLAUDE.md mandando buildar com o
Python do `.venv`, e **smoke test obrigatório no `build.ps1`**: o instalador só é gerado se o exe
empacotado responder `/health` (orçamento de 120s — o modelo Whisper carrega antes do servidor
aceitar conexões; medido 40s nesta máquina). Débito registrado: o NSIS não detecta o app aberto
(instalação híbrida observada em 2026-08-28). Execução distribuída (sonnet/opus) com review por
task e revisão final pelo controlador.

---

## [2026-08-22] Release v2.7.0

**Tag:** https://github.com/L-Bellei/meeting-notes/releases/tag/v2.7.0 · **Merge:** PR #47 (`75baa22`)
**Instalador:** `meeting-notes-2.7.0-windows-amd64-installer.exe`, 143,3 MB, audio-service embutido.

Lança o overhaul do `CardDetailModal` mais as oito correções que estavam acumuladas em `master`
desde a v2.6.0 (PRs #45 e #46). Detalhe do que entrou: as entradas abaixo desta.

**Verificação antes de publicar:** suíte completa no resultado mergeado (`go vet`, `go test ./...`
nos 7 pacotes, `pytest` 41/41, `tsc --noEmit`, `npm run build`), e conferência de que o bundle de
344 MB do audio-service mais o binário de 31 MB estavam em `cmd/desktop/build/bin` antes do NSIS —
o instalador saiu em 143,3 MB contra 143,3 MB da v2.6.0, delta consistente com as mudanças de
código. Essa checagem existe porque a v2.0.0 quase publicou instalador sem o audio-service.

**Duas mudanças visíveis que o usuário validou na janela nativa antes do merge:** cards de reunião
no board ficam só com título (a `description` que servia de preview agora é vazia), e a migration
017 roda no primeiro launch. Ambas registradas em `BACKLOG.md` com o raciocínio de por que não
foram revertidas nem alargadas.

---


---

## [2026-08-22] CardDetailModal — UI/UX, descrição como anotação do usuário — Release pendente

**Plano Superpowers:** `docs/superpowers/plans/2026-08-22-card-detail-modal-ux.md` (9 tasks, Subagent-Driven Development)
**Spec:** `docs/superpowers/specs/2026-08-22-card-detail-modal-ux-design.md`
**Fase do workflow Superpowers:** implementação completa (9/9 tasks, cada uma com review de task) na branch `feat/card-detail-modal-ux`, ainda não integrada — falta abrir o PR e a review final. `master` não muda nesta sessão; ver STATE.md para o que já está lá.

**Entregue — os dez achados de UI/UX investigados nesta mesma data:**
- Um único scroll no corpo do modal; saem as três áreas de scroll aninhadas (corpo + descrição + resumo), que capturavam a roda do mouse.
- `Escape` fecha o modal — era o único do app que não fechava — com `role="dialog"`, `aria-modal` e focus trap.
- Confirmação de exclusão de dois cliques passa a resetar sozinha depois de ~4s (antes nunca resetava) e também ao trocar ou fechar o card.
- Edição de descrição ganha um lápis explícito; clicar no texto não entra mais em edição.
- Optimistic update no checkbox de tasks, com rollback e mensagem de erro por-task.
- Estado vazio de tasks com botão "Gerar tasks", habilitado por `has_transcript`.
- Prioridade e responsável de cada task aparecem na linha.
- Header reescrito: título dominante, barra de 3px na cor do tema, sem badge com fundo colorido.
- Mover de coluna por `<select>` no header, sem precisar fechar o modal e arrastar no board.
- `max-w-[calc(100vw-2rem)]` — o modal encolhe em janela estreita em vez de sangrar.

**O 11º achado, que mudou o desenho mais que os dez juntos:** medido no banco de dev, o card #1
tinha `description` e `summary` byte-a-byte idênticos, **1867 caracteres** cada — a descrição
era a cópia que `BoardCardService.Create` tirava do resumo na criação e nunca ressincronizava.
Editar "a descrição" de um card de reunião era editar uma cópia congelada do resumo, sem
relação nenhuma com o resumo vivo mostrado ao lado. A descrição passa a ser anotação do
usuário, vazia por padrão; a migration `017_card_description_annotations.sql` limpa **apenas**
as descrições ainda idênticas ao resumo, preservando o que foi editado (decisão em
DECISIONS.md).

**Backend:** `has_transcript: boolean` no detalhe do card, via `MeetingRepository.HasTranscript`
(`COUNT(*)`, sem carregar o transcript inteiro), para o botão "Gerar tasks" saber se a operação
é possível antes de o usuário bater num 422.

**Frontend — decomposição em cinco arquivos:** `CardDetailModal.tsx` (~415 linhas) virou casca
mais quatro componentes focados, seguindo o padrão que a aba de temas estabeleceu na v2.6.0:
`CardModalHeader.tsx`, `CardTasksSection.tsx`, `CardNotesSection.tsx` e `ui/ExpandableText.tsx`
(o "ver mais" medido por `scrollHeight` vs `clientHeight`, com `WebkitLineClamp` inline porque o
Tailwind JIT não gera classe de `line-clamp` com valor dinâmico).

**A mesma classe de bug apareceu três vezes neste código:** uma mutation invalidando uma chave
do React Query diferente da que alimenta a view que deveria reagir. Primeiro o checkbox de task
(PR #45), depois o `<select>` de coluna desta branch (`useMoveCard` invalidava só
`["board-cards"]`, mas o select lê `card.column_id` de `["board-card", id]` e revertia
visualmente depois de mover), e depois "Gerar tasks" desta branch (`useGenerateTasks` invalidava
só `["meeting", meetingId]`, mas o estado vazio lê `card.tasks` de `["board-card", id]`, então a
seção continuava mostrando "Nenhuma task" com o servidor já tendo gerado). Os dois casos desta
branch foram corrigidos nos hooks (`useMoveCard` em `useBoard.ts`, `useGenerateTasks` em
`useMeeting.ts`), não nos componentes que os chamam. **Quatro hooks irmãos em `useMeeting.ts`
carregavam o mesmo defeito latente** — `useGenerateSummary`, `useGenerateKeyPoints`,
`useReprocess` e `useRetranscribe` invalidavam só `["meeting", …]`, mas alimentam views que leem
de `["board-card"]`. Fechado na fix wave da review final: extraído o helper único
`invalidateMeetingDerivedQueries(qc, meetingId)` em `useMeeting.ts`, que os seis mutations do
arquivo (os quatro acima, mais `useGenerateTasks` e `useUpdateTask`, que já invalidavam as três
famílias de chave à mão) agora chamam, em vez de deixar um hook correto e quatro errados no mesmo
arquivo.

**Todo defeito relevante achado nas reviews das tasks 4, 5, 6 e 8 era defeito do plano, não do
trabalho dos implementers** — eles transcreveram o plano fielmente; era o plano que estava
errado (Task 5: `useMoveCard` sem a invalidação certa; Task 8: o `onError` do plano restaurava o
snapshot de **todas** as tasks em vez de só a que falhou, então marcar duas tasks em sequência e
uma falhar desmarcava a outra, que tinha tido sucesso). Duas dessas ocorrências foram introduzidas
pela própria correção do controlador para um achado anterior, não pelo plano original: a remoção
do `notesTextareaRef` (para não violar `noUnusedLocals` na Task 4) deixaria a Task 7 sem compilar
se não fosse pega no preflight; e o Shift+Tab escapando do focus trap na Task 4 foi consequência
direta de focar o painel do modal em vez do primeiro elemento focável — a própria correção do
achado anterior daquela mesma task.

**Sem teste de render no frontend, a verificação continua sendo `tsc --noEmit` + `npm run build`
mais roteiro manual na janela nativa.** Os dois bugs corrigidos nos PRs #45/#46 e os achados desta
branch (foco inicial caindo no botão de excluir em vez do painel, select de coluna revertendo,
"Gerar tasks" não atualizando a view) são exatamente o tipo de regressão que um único teste de
montagem pegaria — reforça o débito já registrado no BACKLOG.

**Processo/Qualidade:** brainstorm → spec → plano → execução via Subagent-Driven Development (9
tasks, implementer + review por task) → 15 rulings do controlador registrados no ledger de
execução (`.superpowers/sdd/2026-08-22-card-detail-modal-ux/progress.md`). Tasks 1, 2, 3 e 7
fecharam com review limpa; tasks 5, 6 e 8 precisaram de uma rodada de fix cada. **Task 4
precisou de duas:** a primeira corrigiu o achado original (foco caindo no botão de excluir a
cada re-render), mas a própria correção — focar o painel do modal em vez do primeiro elemento
focável — abriu um novo Important (`Shift+Tab` escapando do focus trap, porque o painel focado
tem `tabIndex={-1}` e ficava fora do seletor de `focusable`); a segunda rodada fechou esse achado
generalizando o handler de `Tab` para tratar qualquer foco fora de `focusable` como o caso de
wrap. Todas resolvidas antes de seguir para a próxima task.

**Parqueado no BACKLOG:** o primitivo `Modal` compartilhado para os outros cinco modais do app
(nenhum tem `role="dialog"` nem focus trap) — ver decisão 4 da spec.

---

## [2026-08-22] Correção dos bugs conhecidos + checkbox de tasks do board — Release pendente

**Plano Superpowers:** `docs/superpowers/plans/2026-08-21-known-bug-fixes.md` (2 tasks, Subagent-Driven Development)
**Fase do workflow Superpowers:** ciclo completo — PR #45 mergeada em `master` (`bbf9fd1`). Sem release: as correções ficam para a próxima versão.

**Entregue:**
- **Fallback GPU→CPU amplo** no `audio-service`: qualquer exceção de inferência na GPU (OOM, driver, DLL) recarrega o modelo em CPU e refaz a transcrição, em vez de só erros de DLL. 3 testes novos, incluindo asserção do log.
- **Quatro correções de frontend**: mensagem de erro de exclusão em pt-BR, cancelamento de drag, fechamento do menu `⋯` em scroll/resize, hambúrguer na Board view.
- **Checkbox de tasks do CardDetailModal nunca gravava** (reportado pelo usuário, fora do plano): `TaskRow` mandava só `{ completed }`, o `updateTaskRequest.Description` é `string` simples, o campo ausente decodificava para `""` e o `TaskService.Update` devolvia **422 "description is required"**. O checkbox controlado revertia e o erro era engolido. Correção em três pontos — reusar o tipo `Task` compartilhado em `BoardCardDetail` (o tipo inline estreito escondia `due_date`, que um spread teria apagado), enviar `{ ...task, completed }` como o `MeetingDetail` já fazia, e invalidar `board-card`/`board-cards` no `useUpdateTask`. Mais `salvando...`/mensagem de erro na linha, para a falha parar de ser silenciosa.

**Armadilha de ambiente descoberta (a mais cara desta sessão):** o **HMR do vite não chega à janela nativa** do `wails dev`. A correção do checkbox foi reportada como "não funcionou" com o código já correto: o navegador em `localhost:34115` aplicava a atualização, a janela do WebView2 seguia com o código do boot. Eu tratei o `hmr update` no log do `wails dev` como prova de que o webview recebeu — é o vite *emitindo*, não o cliente *aplicando*. Registrado no `CLAUDE.md` ao lado da armadilha do watcher só observar `cmd/desktop`.

**Método que resolveu:** o diagnóstico saiu de reproduzir o payload exato contra o app rodando (`{completed:true}` → 422; `{...task,completed:true}` → 200) e de conferir o **banco** depois de cada teste, o que separou "não gravou" de "gravou e a tela não atualizou". A prova final foi o usuário testar na web: uma task passou a `completed` no banco, o que descartou o código e apontou para a janela.

**Parqueado no BACKLOG:** downgrade permanente para CPU até reiniciar o app, log do fallback sem destino no app empacotado, foot-gun na fixture de testes do `transcriber`, e os 10 itens de UI/UX do `CardDetailModal` (investigados, sem decisão de escopo).

**Sequência (PR seguinte, `fix/manual-card-draft-description`):** o bug do rascunho de descrição em cards manuais — `toggleTask`/`addTask`/`removeTask` mandavam o `description` do state local, e como o `PUT /api/board/cards/{id}` **substitui** a descrição, editar sem salvar e clicar num checkbox persistia o rascunho. Passaram a reenviar `card.description` (o valor persistido). Mecanismo confirmado contra a API antes da correção: marcar uma task gravou `'RASCUNHO nao salvo'` como descrição de um card temporário.

---

## [2026-08-21] Prompt único por tema + overhaul da aba de temas — Release v2.6.0

**Plano Superpowers:** `docs/superpowers/plans/2026-08-20-themes-single-prompt-and-sidebar.md`
**Spec:** `docs/superpowers/specs/2026-08-20-themes-single-prompt-and-sidebar-design.md`
**Fase do workflow Superpowers:** finishing concluído (PR #43 mergeada) + release.

**Entregue (7 tasks via Subagent-Driven Development):**
- **Revert dos prompts por tipo** (migration `016` com 3 `DROP COLUMN`): saem `PromptKind`, `Theme.PromptFor`, `models.ThemePrompts`; `ThemeService.Create/Update` recebem `customPrompt string`. `internal/ai` intocado. Motivo: os 3 campos estavam **vazios em todos os temas** do banco de produção.
- **Painel de temas fixável** (`sidebar_pinned` em settings), sem auto-close ao selecionar, `Ctrl+B`, recolhe no Board e retoma ao voltar.
- **Chip de filtro ativo** no header de Reuniões — antes nada indicava filtro com a gaveta fechada.
- **Linha reescrita**: barra de cor de 3px, badges de prompt/auto-board, menu `⋯` sempre visível, três **botões irmãos** (corrige interativo aninhado).
- **Exclusão com confirmação escrita** usando a contagem de reuniões **diretas** e o efeito real das FKs `ON DELETE SET NULL`.
- **Hierarquia de 2 níveis** validada no service (auto-referência / pai-com-pai / tema-com-filhos → 422) + drag-and-drop com faixa de raiz; expansão em `localStorage`, podada contra temas existentes.
- **Modal unificado** de criar/editar com cor, descrição e prompt.

**Bugs achados testando o app rodando (não pelo review estático):**
- **Faixa "mover para a raiz" era UI morta** — `useDroppable` registrava no contexto default do dnd-kit porque o hook rodava no componente que renderiza o `DndContext`. Rebaixar tema era porta de mão única. (Critical na review final.)
- **Contagem errada na confirmação de exclusão** — usava a soma que inclui reuniões dos filhos.
- **`{...drag.attributes}` reaninhava interativos** — dnd-kit emite `role="button" tabIndex=0` mesmo desabilitado, desfazendo a correção de acessibilidade da própria branch.
- **Corrida no boot da query de settings** — `useSettings` disparava antes de `initApi(port)`, URL relativa retornava HTML, query morria em erro; o pino então parecia morto (clique mandava o valor que já estava no banco). Corrigido com gate de readiness via `useSyncExternalStore`. **Reportado pelo usuário**, não pelos reviews.

**Processo/Qualidade:** brainstorm → spec → plano → execução TDD (7 tasks, implementer + task-reviewer por task) → review final whole-branch (opus): *Ready to merge **No*** com 1 Critical + 2 Important → fix wave de 10 achados → re-review (9/10) → 1 minor parqueado. Duas decisões de "plano vs review" foram levadas ao usuário.

**Build/empacotamento:** o `.spec` do PyInstaller **estava perdido** (vivia em diretório gitignored, nunca commitado). Recriado, validado com `device: cuda` (1,9 GB) e depois reduzido a CPU-only (344 MB) por decisão do usuário. Agora **rastreado no git**. Instalador de 144 MB validado ponta a ponta: o binário de produção sobe o **próprio** bundle e o `/health` responde `model_loaded: true`.

**Decisões transversais registradas:** prompt único (revisita 2026-04-29 e 2026-07-21), localStorage para estado efêmero de UI vs settings no banco, teto de 2 níveis na hierarquia, e **instalador CPU-only** (descoberta de que produção nunca teve CUDA).

**Bloqueios:** o build da release ficou bloqueado até o `.spec` ser recriado do zero — não havia cópia do bundle nem do spec em nenhum lugar da máquina.

---

## [2026-07-21] Prompts personalizados por tipo de geração — Release v2.5.0

**Plano Superpowers:** `docs/superpowers/plans/2026-07-20-theme-type-prompts.md`
**Spec:** `docs/superpowers/specs/2026-07-20-theme-type-prompts-design.md`
**Fase do workflow Superpowers:** finishing concluído (PR #40 mergeada) + release.

**Entregue (4 tasks via Subagent-Driven Development):**
- **Migration 015** + `Theme.CustomSummaryPrompt/CustomKeyPointsPrompt/CustomTasksPrompt` + `Theme.PromptFor(kind)` (precedência específico → geral → `""`) + repository.
- **`models.ThemePrompts`** (General/Summary/KeyPoints/Tasks) threadado por `ThemeService.Create/Update` + request structs do handler (evita 4 strings posicionais).
- Geração (3 handlers + orchestrator `runAIGeneration`) resolve por tipo via `PromptFor`. **Assinaturas de AI client e generation services inalteradas** (o degrau `"" → default` já é feito por `buildInstruction`).
- **Frontend**: `ThemeEditModal` com "Prompt geral" + 3 textareas (resumo/pontos/tarefas) + hint de precedência; tipo `Theme` + payload de update.

**Estrutura escolhida:** geral + 3 overrides (revisita a decisão de 2026-04-29 "customPrompt campo único", que era YAGNI deliberado). Zero perda de dados: temas existentes caem no geral via fallback.

**Processo/Qualidade:** brainstorm → spec → plano → execução TDD (implementer haiku + task-reviewer sonnet por task) → review final whole-branch (opus): *Ready to merge: Yes*, 0 Critical/Important. 3 Minors deferidos (dedup cosmético no handler; gofmt align — moot por CRLF do repo; create sem prompts — escopo planejado). Validado ao vivo (migration 015 aplica; resumo segue prompt específico, pontos/tarefas caem no geral).

**Release:** bump 2.4.2 → 2.5.0 (PR #41, minor), instalador via `build.ps1` (`dist/meeting-notes-2.5.0-windows-amd64-installer.exe`, 125.7 MB), tag `v2.5.0` + GitHub Release.

**Bloqueios:** merges de PR (#40, #41) exigiram aprovação explícita do usuário (classificador de auto-mode).

---

## [2026-07-20] Whisper "auto" — detecção real de idioma + exibição — Release v2.4.2

**Plano Superpowers:** `docs/superpowers/plans/2026-07-20-whisper-auto-language.md`
**Spec:** `docs/superpowers/specs/2026-07-20-whisper-auto-language-detection-design.md`
**Fase do workflow Superpowers:** finishing concluído (PR #37 mergeada) + release.

**Entregue (4 tasks via Subagent-Driven Development):**
- **Python** (`audio-service/transcriber.py`): `"auto"`/`""`/`None` → `language=None` no faster-whisper (detecção real); removido o fallback silencioso `or self.default_language` e, no cleanup do review final, o próprio estado morto `default_language`/`WHISPER_LANGUAGE`.
- **Migration 014** + `Meeting.Language *string` + repository (SELECT/UPDATE/scan; round-trip testado, inclusive NULL).
- **Orchestrator**: encaminha `whisper_language` cru (inclui `"auto"`) e persiste `trResp.Language` nos **dois** caminhos (captura e retranscribe).
- **Frontend**: tipo `Meeting.language`, helper `languageLabel` (nomes PT + fallback pro código), badge no MeetingDetail (só quando há idioma). IA já é agnóstica de idioma → sem mudança de IA.

**Processo/Qualidade:** brainstorm → spec → plano → execução TDD (implementer haiku + task-reviewer sonnet por task) → review final whole-branch (opus): *Ready to merge: Yes*, 0 Critical/Important. 3 Minors triados: 2 corrigidos (dead `default_language`, hardening de teste), 1 deferido (teste dedicado do retranscribe — bloco byte-idêntico ao caminho de captura já coberto).

**Verificação:** `go vet`/`go test ./...` verde; Python `pytest` (transcriber) verde; `tsc`/`build` ok. Validado ao vivo via `wails dev` (migration 014 aplica, boot limpo, audio-service CUDA saudável, badge de idioma).

**Release:** bump 2.4.1 → 2.4.2 (PR #38), instalador via `build.ps1` (`dist/meeting-notes-2.4.2-windows-amd64-installer.exe`, 125.7 MB), tag `v2.4.2` + GitHub Release.

**Bloqueios:** merges de PR (#37, #38) exigiram aprovação explícita do usuário (classificador de auto-mode do Claude Code).

---

## [2026-07-18] Fix tray clicks/hotkey + overlay meeting guard — Release v2.4.1

**Sem plano Superpowers** — bugfix ad-hoc + release (mesmo padrão de #32/#33-34).

**Fase do workflow Superpowers:** N/A (implement → review inline → finishing).

**Entregue:**
- **Tray clicks + hotkey global** (`45c9e6a`, PR #35): criação da janela, registro do hotkey e message loop movidos para uma única OS thread travada (`run()` com `LockOSThread`), corrigindo thread affinity do Win32 que fazia cliques do ícone e o hotkey serem perdidos. Teardown via `WM_CLOSE` na thread do loop; `WM_NULL` pós-`TrackPopupMenu` (KB135788) para o menu dispensar corretamente.
- **Overlay meeting guard** (mesmo PR): `HideIfMeeting(meetingID)` impede que um status terminal (transcribing/processing/completed/failed) de uma reunião anterior esconda o overlay de uma gravação mais nova. Coberto por `cmd/desktop/overlay_test.go` (2 casos).
- Bump `productVersion` 2.4.0 → 2.4.1 (PR #36; `master` protegido).
- Instalador via `build.ps1`: `dist/meeting-notes-2.4.1-windows-amd64-installer.exe` (125.7 MB, audio-service embutido).
- Tag `v2.4.1` + GitHub Release publicada com o instalador.

**Verificação:** `go vet ./...` limpo, `go test ./...` verde (inclui os testes do guard), ambos entry points compilam; app validado via `wails dev` (audio-service saudável em CUDA, monitor de saúde recuperando após o load do modelo `medium`).

**Decisão transversal registrada em DECISIONS.md:**
- Toda janela Win32 em Go: criação + registro de hotkey + message loop na mesma OS thread travada (generaliza a decisão de 2026-05-01 do overlay para o tray).

**Bloqueios:** merges de PR (`#35`, `#36`) bloqueados pelo classificador de auto-mode do Claude Code → exigiram aprovação explícita do usuário.

---

## [2026-06-06] Release v2.4.0

**Sem plano Superpowers** — sessão de empacotamento/release.

**Fase do workflow Superpowers:** N/A.

**Entregue:**
- Bump `productVersion` 2.3.0 → 2.4.0 (PR #33; `master` protegido exige PR).
- Instalador via `build.ps1`: `dist/meeting-notes-2.4.0-windows-amd64-installer.exe` (125.7 MB, audio-service embutido).
- Tag `v2.4.0` + GitHub Release publicada com o instalador.

**Conteúdo da release:** guard de IA não-configurada, avisos/contramedidas, degradação graciosa do pipeline, resiliência do audio-service e fix do audio-service em dev (entregues na sessão de 2026-06-05, PR #32).

**Correção de doc:** `CLAUDE.md` atualizado — o build canônico é `build.ps1` (não `wails build -nsis` direto, que omite o bundle do audio-service).

**Bloqueios:** push direto a `master` rejeitado por branch protection → bump teve de ir via PR.

---

## [2026-06-05] Fix audio-service em dev + guard de IA não-configurada e resiliência

**Sem plano Superpowers** — conduzido via plan-mode ad-hoc. PR #32 (branch `feat/ai-config-guard-and-resilience`).

**Fase do workflow Superpowers:** finishing (PR aberta, aguardando review/merge).

**Entregue:**
- **Fix audio-service em dev** (`f4aad63`): `startAudioService` usava bundle de release stale; agora pula `-dev.exe` e `findAudioServiceDir` exige `main.py`. Também `taskkill /F /T` no shutdown e `CREATE_NO_WINDOW`.
- **Guard de IA + avisos** (`f1e673b`): desabilita UI dependente de IA (banner/tooltip), degradação graciosa do pipeline (transcrição preservada em vez de FAILED), sentinels de erro (`ai.ErrNotConfigured`/`ErrAIAuthFailed`) corrigindo o caminho 503 morto, e monitor de saúde do audio-service mid-session.

**Verificação:** `go test ./internal/...` ✅, builds ✅, `tsc` ✅; 5 cenários validados manualmente via wails dev (baseline configurada, banner não-configurada + restauração reativa, barra de áudio indisponível + recuperação).

**Decisões transversais registradas em DECISIONS.md:**
- Degradação graciosa do pipeline quando IA não configurada
- Sentinels de erro de IA para mapeamento de status HTTP
- Monitor de saúde do audio-service é desktop-only (eventos Wails)

**Outros:** loading screen (`docs/superpowers/plans/2026-05-02-loading-screen.md`) verificada como completa.

---

## [2026-05-07] AudioPlayer fixes, settings save fix, release v2.3.0

**Sem plano Superpowers** — correções pós-finishing sobre `fix/whisper-hallucination-2.2.5`.

**Fase do workflow Superpowers:** N/A.

**Problemas encontrados e corrigidos:**
- `keep_audio` ausente no `validSettings` — qualquer PUT em `/api/settings` falhava silenciosamente
- AudioContext capturava permanentemente o `<audio>` element; fechar o contexto silenciava o áudio — removido completamente
- `bg-card` invisível (transparente): cor `card` não existia na paleta Tailwind do projeto
- Player ficava atrás de outros elementos apesar de `z-[9999]`: stacking context do componente pai limitava o z-index — corrigido com `createPortal(content, document.body)`
- Drag com `left/top` causava salto na primeira movimentação — substituído por `transform: translate(x, y)`

**Decisões transversais registradas em DECISIONS.md:**
- `createPortal` para widgets flutuantes
- AudioPlayer sem AudioContext (plain `<audio>`)
- Tailwind config com cor `card` explícita

**Entregável:** release v2.3.0 publicada no GitHub (PR #30), installer em `dist/`.

---

## [2026-05-06] Audio Resilience, Player & Transcription Diagnostics (v2.2.5)

**Plano Superpowers:** `docs/superpowers/plans/2026-05-06-audio-resilience-player.md`
**Spec:** `docs/superpowers/specs/2026-05-06-audio-resilience-player-design.md`
**Fase do workflow Superpowers:** finishing (aguardando decisão do usuário pós-teste).

**O que foi entregue (12 tarefas via Subagent-Driven Development):**
- Fix imediato: `vad_filter=True` removido do `transcriber.py` (causava falha completa no PyInstaller bundle)
- Migrations 011 (`audio_path`, `error_message`) e 012 (`keep_audio` setting)
- `Meeting` struct + repository atualizados (AudioPath, ErrorMessage em todas as queries)
- Pre-flight checks de transcrição: `CheckModelLoaded` + `ValidateWAVFile` (TDD)
- Orchestrator revisado: `audio_path` persistido imediatamente após `StopRecording`, erro real salvo em `error_message`, lógica `keep_audio` pós-transcrição
- `RetranscribeRecording` + `RunRetranscribePipeline` no orchestrator
- Handlers: `GET /api/meetings/{id}/audio` + `POST /api/meetings/{id}/retranscribe` (com testes)
- Frontend: tipos `audio_path`/`error_message`, `keep_audio` em Settings, `useRetranscribe` hook
- SettingsModal: toggle "Guardar áudio das reuniões" na aba Transcrição
- MeetingDetail: ícone Volume2, display de `error_message`, botão retry
- `AudioSpectrumVisualizer`: Web Audio API + Canvas animado
- `AudioPlayer`: widget flutuante `fixed bottom-4 right-4`, seek, ±15s centralizados, espectro
- Build v2.2.5 gerado: `dist/meeting-notes-2.2.5-windows-amd64-installer.exe`

**Decisões transversais registradas em DECISIONS.md:**
- WAV permanece no dir do audio-service (Approach A)
- `vad_filter` removido do PyInstaller bundle

---

## [2026-05-05] Fix segunda instância + Release v2.2.4

**Sem plano Superpowers** — bugfix direto.

**Fase do workflow Superpowers:** N/A.

**Problema:** Ao fechar a janela e reabrir o app pelo atalho do Windows, um novo processo Wails era lançado e travava (colisão de SQLite, tray duplicado, porta HTTP diferente). Reinicialização da máquina era necessária.

**Causa raiz:** Nenhum mecanismo de single-instance existia no projeto.

**O que foi entregue:**
- `options.SingleInstanceLock` adicionado ao `options.App{}` em `cmd/desktop/main.go`
- Método `onSecondInstanceLaunch` em `cmd/desktop/app.go` (unexported para evitar geração de bindings TypeScript desnecessários) — chama `Show` + `WindowUnminimise` na instância existente; segunda instância encerra limpa
- Build v2.2.4 gerado e release publicada no GitHub (PR #28)

**Decisões transversais registradas em DECISIONS.md:** nenhuma.

---

## [2026-05-01] Recording Overlay + Fixes de gravação — v2.2.0

**Features/Fixes:** Overlay Win32, delete de reunião órfã, poll de /health no startup, CUDA auto-detect.

**Planos Superpowers:**
- `docs/superpowers/plans/2026-05-01-fixes-recording-startup.md` — concluído
- `docs/superpowers/plans/2026-05-01-recording-overlay-widget.md` — concluído

**Fase final:** `finishing` — todos os PRs (#8-#15) mergeados, release v2.2.0 publicada no GitHub com installer atualizado.

**O que foi entregue:** Ver STATE.md — lista completa dos 6 entregáveis.

**Decisões transversais registradas em DECISIONS.md:**
- Win32 overlay: `LockOSThread` + canal `ready` para thread affinity
- CUDA audio-service: pré-load de DLLs via `ctypes.CDLL` + detecção via `ctranslate2.get_cuda_device_count()`

**Bloqueios encontrados:**
- Overlay nunca aparecia: `StartRecording` atualizava status no banco mas não chamava `o.notify()` — corrigido
- Overlay Win32 thread affinity: janela criada em goroutine sem `LockOSThread`, eventos nunca chegavam ao loop — corrigido movendo criação para dentro da goroutine fixada
- Transcrição travada em "transcribing": ctranslate2 não encontrava `cublas64_12.dll` porque usa `LoadLibrary` ignorando `os.add_dll_directory` — corrigido com pré-load via `ctypes.CDLL`
- Serviço de áudio com código antigo após reinício do dev: processo `audio-service.exe` persistia entre sessões — matar com `taskkill /F /IM audio-service.exe` antes de `wails dev`

---

## [2026-04-29] Publicação v2.0.0 e infraestrutura do repositório

**Feature:** Nenhuma nova — sessão de publicação e organização.

**Fase do workflow Superpowers:** N/A (pós-finishing).

**O que foi feito:**
- Vinculação ao repositório remoto `https://github.com/L-Bellei/meeting-notes`
- Repositório tornado público com branch protection (`protect-master` ruleset)
- PR #1: `chore/gitignore-e-cleanup` — `.gitignore` expandido para artefatos de build
- PR #2: `docs/update-readme-v2` — README atualizado para v2.0.0
- Release de desenvolvimento `v2.0.0` publicada no GitHub com installer anexado
- Documentação de continuidade criada (`.claude/`, `CLAUDE.md`)

**Decisões transversais:** nenhuma nova (ver `DECISIONS.md`).

**Bloqueios encontrados:**
- Primeiro installer copiado para dist era pré-existente (build anterior sem kanban); corrigido forçando rebuild com `wails build -nsis` e NSIS no PATH

---

## [2026-04-29] Kanban Board — v2.0.0

**Feature:** Global Kanban Board com drag-and-drop, colunas configuráveis, CardDetailModal, filtros e auto-add por tema.

**Plano Superpowers:** `C:\Users\leo_b\.claude\plans\functional-honking-moler.md` (7 tasks, todas concluídas)

**Spec:** `docs/superpowers/specs/2026-04-29-kanban-board-design.md`

**Fase final:** `finishing` — mergeado em `master`, tag `v2.0.0` criada, installer gerado em `dist/meeting-notes-2.0.0-windows-amd64-installer.exe`.

**O que foi entregue:**
- Migration 007: tabelas `board_columns` (seed: Backlog / Em Andamento / Concluído) e `board_cards`
- Repositories: `BoardColumnRepository`, `BoardCardRepository` com rebalanceamento automático de posições
- Services: `BoardColumnService`, `BoardCardService`
- Handler: `BoardHandler` com rotas CRUD de colunas e cards + PATCH `/move`
- Frontend: `BoardView`, `KanbanColumn`, `KanbanCard` (drag-and-drop @dnd-kit), `CardDetailModal`, `BoardFilters`, `ColumnSettingsPanel`
- Hook: `useBoard.ts`, `useBoardColumns.ts`
- Navegação: botão "Board" na Toolbar, `activeView` state em App.tsx
- MeetingDetail: botão "Adicionar ao Board" + badge de card existente
- Theme: campo `auto_add_to_board` + hook no orchestrator para auto-criar card após processamento

**Decisões transversais registradas em DECISIONS.md:**
- Float positions + rebalanceamento
- customPrompt campo único
- Board global, numeração imutável
- Seed de colunas padrão com IDs fixos
- Processo de build do installer (NSIS path)

**Bloqueios encontrados:**
- `makensis` não estava no PATH do bash; resolvido adicionando `/c/Program Files (x86)/NSIS` temporariamente
- Primeiro installer copiado para dist era de build anterior (sem o board); corrigido após identificar a causa
