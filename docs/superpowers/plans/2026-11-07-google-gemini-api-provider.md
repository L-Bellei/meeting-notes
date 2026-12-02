# Google Gemini API — Plano de implementação

**Status: implementação concluída e aprovada.** A validação automatizada passou; o smoke real
da API não foi executado e depende de autorização separada, chave inserida no app e projeto Free
sem billing.

**Objetivo:** adicionar Google Gemini API como provedor selecionável, mantendo Claude Code,
permitindo modelo gratuito e pago com consentimentos explícitos, sem alterar os contratos do
pipeline.

**Spec:** `docs/superpowers/specs/2026-11-07-google-gemini-api-provider-design.md`

## Restrições gerais

- Manter `AIClient` e os serviços de resumo, pontos-chave e tarefas.
- Manter os dois entry points (`cmd/api` e `cmd/desktop`) em sincronia.
- Preservar valores e credenciais existentes; migration aditiva, sem apagar dados.
- Manter `ai_provider=claude-code` em bancos atualizados e só usar Gemini após seleção explícita.
- Não devolver chaves em `GET /api/settings`; usar `x-goog-api-key` e nunca logar credenciais.
- Não fazer chamadas de rede em health/configuration checks, nem retry/fallback automático.
- Testes automatizados não chamam a Google: usar transporte/servidor HTTP falso.
- O smoke real é manual, no nível gratuito, com texto sintético e sem faturamento associado.

## Etapas

1. **Concluído — criar testes de regressão primeiro.** Cobrir seleção provider-aware, compatibilidade do
   valor legado `claude-code`, validação de chaves de configuração, omissão da chave Gemini
   em `GET /api/settings` e gating por configuração/consentimento.
2. **Concluído — implementar `GeminiClient` isolado.** Usar `net/http` e endpoint oficial
   `models/{model}:generateContent`; testar header de autenticação, prompts, JSON estruturado,
   tokens de `usageMetadata`, cancelamento/timeout e respostas/erros HTTP. Sanitizar erros
   para nunca expor a API key.
3. **Concluído — ativar seleção e persistência de provedor.** Whitelist/enums de settings, migration
   aditiva com defaults Gemini, preservação da configuração existente e resolução do
   `DynamicAIClient` para Claude Code ou Gemini API.
4. **Concluído — tornar health e teste provider-aware.** `Configured` permanece puro; health não faz
   requisição remota. O endpoint explícito “Testar conexão” usa o provedor/modelo salvo e
   faz uma chamada mínima. Registrar erros de autenticação, quota e modelo de forma clara.
   Atualizar wiring/rotas nos dois entry points.
5. **Concluído — atualizar Configurações e gating da UI.** Adicionar seletor de provedor, chave Gemini
   mascarada, seletor de modelo com rótulos gratuito/pago e custom tratado como pago. Exigir
   confirmação de privacidade antes de habilitar modelo gratuito e confirmação de cobrança
   ao selecionar modelo pago; auto-geração não pode contornar esses bloqueios.
6. **Concluído — testar comportamento de ponta a ponta sem rede.** Testes Go do cliente/resolução/handlers
   e testes frontend para persistência, segredo não exposto, consentimentos, erros e mudança
   de provedor. Rodar `go test ./...`, lint, testes e build frontend; `git diff --check`.
7. **Pendente — executar smoke manual gratuito com o usuário.** Confirmar projeto AI Studio no nível
   Free, sem billing; inserir a chave somente no app; testar uma transcrição sintética em
   português. Conferir chamadas, JSON, tokens, persistência e consumo no painel. Não usar
   transcrição real nem modelo pago nesta etapa.
8. **Concluído — revisar e atualizar continuidade/documentação.** Revisar os dois entry points e o diff;
   atualizar README/CLAUDE.md para refletir Claude Code + Gemini API, `DECISIONS.md`,
   `CHANGELOG.md`, `BACKLOG.md` e `STATE.md`. Não criar release nem fazer commit sem pedido.

## Critérios de aceite

- O usuário pode selecionar Gemini API ou Claude Code sem perder configurações existentes.
- Resumo, pontos-chave e tarefas do Gemini respeitam os formatos e o idioma atuais; tokens e
  modelo usado ficam registrados.
- Chave Gemini não aparece em respostas HTTP, logs, erros, diffs ou telemetria.
- Modelo gratuito exige aceitação prévia do aviso de dados; modelo pago/custom exige
  confirmação de cobrança antes de ser habilitado.
- Configuração ausente/consentimento ausente bloqueia uso tanto na UI quanto no backend.
- Health não gasta quota; apenas teste ou geração explícita chama a API.
- Rate limit e erros são visíveis, sem retry nem fallback silencioso.
- O smoke real usa apenas modelo gratuito, projeto sem faturamento e texto sintético.
