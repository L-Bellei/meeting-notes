# Google Gemini API como provedor selecionável

**Data:** 2026-11-07  
**Status:** implementação concluída; smoke manual do nível gratuito pendente de autorização
separada. Nenhuma chamada real à API foi realizada nesta etapa.

## Contexto

O Meeting Notes atualmente usa `ClaudeCodeClient` como único cliente ativo. `AIClient` já
define as operações necessárias para resumo, pontos-chave e tarefas, mas `DynamicAIClient`
ignora `ai_provider`; essa configuração continua no banco como legado (`claude-code`) e o
`SettingsService` não permite alterá-la. A tela de IA também era específica do Claude Code.
O README foi corrigido nesta implementação para refletir os provedores e o fluxo atuais.

O Google Gemini Developer API é uma integração separada do Google AI Plus. A cota gratuita
está disponível somente para alguns modelos, tem limites por projeto e permite que o Google
use o conteúdo para melhorar seus produtos, inclusive com revisão humana. O nível pago é
cobrado por uso e, segundo os termos atuais, não usa prompts e respostas para melhoria de
produtos. Esses termos e preços podem mudar.

Fontes oficiais consultadas em 2026-11-07:

- [Gemini API pricing](https://ai.google.dev/gemini-api/docs/pricing)
- [Gemini API rate limits](https://ai.google.dev/gemini-api/docs/rate-limits)
- [Gemini API terms](https://ai.google.dev/gemini-api/terms)
- [GenerateContent API](https://ai.google.dev/api/generate-content)
- [Structured outputs](https://ai.google.dev/gemini-api/docs/structured-output)

## Objetivo

Adicionar **Google Gemini API** como opção de provedor, preservando Claude Code e o contrato
existente do pipeline. O modelo inicial para o teste gratuito será `gemini-3.8-flash`; a UI
também poderá selecionar modelos pagos.

## Experiência e decisões

- A seleção de provedor será persistida em `ai_provider`, com valores `claude-code` e
  `gemini-api`. Dados existentes permanecem em `claude-code`; trocar de provedor não apaga
  credenciais.
- O Gemini usa `gemini_api_key` e `gemini_model`. O default é `gemini-3.8-flash`, atualmente
  listado pela Google como gratuito. A seleção inclui opções gratuitas/pagas e um campo para
  ID customizado; IDs não reconhecidos são tratados como pagos por segurança.
- A chave é armazenada localmente no SQLite, seguindo o padrão existente do token Claude:
  mascarada na UI, omitida da resposta de configurações e substituída apenas quando uma nova
  chave é informada. O valor não é criptografado em repouso. As requisições usam o header
  `x-goog-api-key`, nunca a URL; erros e logs não podem expor a chave.
- Antes de habilitar o modelo gratuito, Configurações exige confirmação de que o Google pode
  usar os dados para melhorar produtos e de que revisores podem analisá-los. A interface
  orienta a não enviar conteúdo sensível, confidencial ou pessoal.
- Ao selecionar um modelo pago ou desconhecido, Configurações exibe aviso de cobrança e exige
  confirmação antes de salvar a seleção. O app informa que a tarifação muda e aponta para a
  página oficial; não promete um teto de gasto próprio.
- O teste real de uso usará somente o modelo gratuito e uma transcrição sintética, sem dados
  confidenciais e sem projeto Google Cloud com faturamento habilitado. O usuário não deve
  compartilhar a chave no chat; ela será inserida localmente no app.
- A confirmação acontece em Configurações, antes de o pipeline automático poder enviar dados,
  evitando interromper uma geração iniciada ao fim da gravação.
- `/api/ai/health` e a checagem de configuração não fazem chamadas remotas. Apenas “Testar
  conexão” ou a geração solicitada pelo usuário consomem cota/chamam o modelo.
- Falhas de quota, autenticação ou rede são mostradas sem fallback silencioso para Claude ou
  outro modelo, e sem retry automático.

## Limites de escopo

- Não integrar o Google AI Plus, Antigravity CLI, Gemini CLI ou login OAuth do Google.
- Não usar transcrições reais ou confidenciais na validação da cota gratuita.
- Não instalar ferramentas nem adicionar runtime externo; o cliente deve chamar a API a
  partir do backend Go.
- Não remover nem reescrever a configuração Claude Code, nem reintroduzir os providers
  Anthropic/OpenAI por API key removidos pela migration 018.
- Não prometer uma cota mensal fixa: limites RPM/TPM/RPD dependem do modelo e do projeto.
- Não ativar faturamento ou executar chamadas a modelos pagos durante o teste gratuito.

## Compatibilidade e erros

- Preservar a interface `AIClient` e os consumidores em `SummaryService`,
  `KeyPointService`, `TaskService` e `Orchestrator`.
- Reativar `ai_provider` como configuração gravável e manter `claude-code` como valor
  compatível com os bancos existentes. Adicionar configurações Gemini por migration aditiva,
  sem apagar tokens nem selecionar Gemini automaticamente.
- Mapear `promptTokenCount` e tokens de saída, incluindo pensamentos quando informado, para
  os contadores já persistidos; validar o mapeamento com `usageMetadata`.
- Erros 401/403, 429/limite de quota, modelo indisponível, conteúdo bloqueado, resposta sem
  texto e JSON inválido devem permanecer explícitos. Nunca registrar a chave.

## Validação do teste de uso

1. Confirmar no AI Studio que o projeto está no nível gratuito e sem faturamento associado.
2. Selecionar `Google Gemini API` + `gemini-3.8-flash`, registrar a confirmação de privacidade
   e inserir a chave localmente.
3. Executar “Testar conexão” e processar uma reunião sintética em português; essa execução
   completa faz uma chamada de teste e chamadas para resumo, pontos-chave e tarefas.
4. Verificar JSON, conteúdo, idioma, tokens e `model_used` persistidos, além de conferir uso e
   limites na página autenticada do AI Studio.
5. Confirmar que exceder quota apresenta erro sem repetição automática ou troca de provedor.

O teste gratuito não comprova privacidade adequada para conteúdo confidencial. Uso real de
transcrições exige que o usuário aceite a política de dados da Google para o nível escolhido.
