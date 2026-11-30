# mt — issue tracker pessoal, git-friendly

`mt` é um issue tracker pessoal baseado em arquivos: cada **Issue** é um
arquivo Markdown com frontmatter YAML, versionável em Git, operado por um
CLI de binário único (Go, sem runtime externo). Um **Vault** — um diretório
com as Issues de um domínio e sua configuração — é a unidade de escopo de
priorização e de `pick-next`. Tudo é legível por humanos e por LLMs, e o Git
é o histórico.

Para o vocabulário exato do domínio (Issue, Vault, Bookmark, Rank, Backlog,
Deferred until, Deadline, Status), veja [`CONTEXT.md`](CONTEXT.md).

## Instalação

### Binário único a partir do fonte

```sh
make build                       # compila bin/mt
install -m 0755 bin/mt ~/.local/bin/mt   # ou qualquer diretório no PATH
```

O binário é único e não exige runtime externo; é só copiá-lo para outra
máquina.

### Via mise (como o nd)

Com um tag de versão no repositório (ex.: `v1.0.0`), o `mt` entra no mise
pelo backend `go:` — a mesma entrada única do `nd` no config global:

```toml
# ~/.config/mise/config.toml
[tools]
"go:github.com/Sanmoo/my-tasks2/cmd/mt" = "latest"
```

```sh
mise install
```

O mise baixa, compila e cria o shim de `mt`. Sem tags, o backend `go:` não
resolve versão — nesse caso use a instalação a partir do fonte acima (ou
`go install github.com/Sanmoo/my-tasks2/cmd/mt@latest` após o primeiro
tag).

## Começo rápido

```sh
# 1. Cria um vault com prefixo de ID derivado do nome do diretório
mt init ~/dev/pkm/.vault

# 2. Registra o bookmark e o define como padrão (config global)
mt bookmark add pkm ~/dev/pkm/.vault
printf 'default: pkm\nbookmarks:\n  pkm: ~/dev/pkm/.vault\n' \
  > ~/.config/mt/config.yaml

# 3. A partir daqui, os comandos funcionam sem endereçar nada:
#    o bookmark padrão resolve o vault.
mt create "comprar material"
mt q "ideia rápida"                  # imprime só o ID
mt list
```

## Endereçamento de vault

Comandos que operam sobre um vault o resolvem nesta ordem de precedência:

1. `@bookmark` — o token `@nome` pode aparecer em qualquer posição dos args
   (ex.: `mt list @pkm`);
2. `--vault <path>` — flag global de qualquer comando (ex.: `mt list --vault ~/dev/pkm/.vault`);
3. `default` — o bookmark padrão da config global.

Sem nenhum dos três, o comando falha com instruções no stderr (exit 1). Não
há detecção por diretório corrente: o vault é sempre endereçado
explicitamente.

## Comandos

Resumo:

| Comando | O que faz |
| --- | --- |
| `mt init [dir]` | cria um Vault (`issues/` + `mt.yaml`) |
| `mt create <título>` | cria uma Issue (encaixa por padrão; `--no-place` deixa no Backlog) |
| `mt q <título>` | cria uma Issue e imprime só o ID (mesmas flags do create) |
| `mt show <id>` | mostra a Issue renderizada (header, metadados, corpo) |
| `mt edit <id>` | abre a Issue no `$EDITOR` |
| `mt done <id> [comentário]` (alias `close`) | fecha a Issue (carimba `completed_at`), anexando o comentário final |
| `mt reopen <id> [comentário]` | reabre (limpa `completed_at`, `started_at` e o Claim), anexando o comentário final |
| `mt status <id> <status> [comentário]` | transição livre de status, anexando o comentário final |
| `mt defer <id> <quando>` | adia a Issue até uma data/hora |
| `mt undefer [id]` | limpa `deferred_until` (todas as expiradas, ou uma Issue) |
| `mt dep add <id> <bloqueador>` / `mt dep rm <id> <bloqueador>` | registra/remove dependência (`blocked_by`) |
| `mt claim <id> <quem>` / `mt unclaim <id>` | grava/limpa `claimed_by` (posse antes de iniciar) |
| `mt comment <id> <texto>` | anexa um comentário com timestamp (texto em branco é erro) |
| `mt list` | lista na ordem de prioridade |
| `mt ready` | lista as Issues disponíveis agora |
| `mt overdue` | atenção temporal: Deferrais expiradas, depois Deadlines estourados |
| `mt pick-next` | inicia a próxima Issue disponível |
| `mt prioritize` | prioriza no `$EDITOR` (fila × Backlog) |
| `mt top <id>` / `mt bottom <id>` | move para a primeira/última posição da fila |
| `mt rank <id> <n>` | insere na posição `n` da fila |
| `mt place <id>` | descobre o Rank por Comparações (busca binária) |
| `mt unrank <id>` | devolve a Issue ao Backlog |
| `mt check [--fix]` | audita a integridade do Vault |
| `mt bookmark add/list/rm` | gerencia a config global |
| `mt help [comando]` | ajuda de qualquer comando |

### `mt init [dir]`

Cria um vault em `dir` (padrão: diretório corrente): o diretório `issues/`
e o arquivo de configuração `mt.yaml` com o prefixo de ID e a lista de
status. Recusa sobrescrever um vault existente.

```sh
mt init ~/dev/pkm/.vault
# → Vault ready at /home/sanmoo/dev/pkm/.vault
```

- `--prefix <p>` — prefixo de ID (padrão: derivado do nome do diretório,
  minúsculo, sem não-alfanuméricos, ≤ 8 caracteres);
- `--status <s>` — status do vault, repetível (padrão: `open`,
  `in_progress`, `done`).

### `mt create <título>` e `mt q <título>`

Escrevem uma nova Issue (`issues/<id>.md`) com o schema da spec: `title`,
`status: open`, `labels` e `created_at` no frontmatter, e o corpo vazio
(`## Description`, `## Notes`, `## Comments`). O ID é o prefixo do vault
mais um sufixo aleatório curto (`pkm-055`); `created_at` é carimbado
automaticamente. O título é a junção dos argumentos restantes — não precisa
de aspas no shell.

```sh
mt create "[Niver Edu] comprar material de Assaí"
# → Created pkm-055

mt create "ideia para depois" --label compras
# → Created pkm-5qa8

mt q "anotar rápido"
# → pkm-07r0        (só o ID — para capturar sem sair do fluxo)
```

- `--label <l>` — label livre, repetível (create).
- `-t`/`--top` — cria a Issue já na posição 1 da fila, deslocando as demais
  (mesma semântica do `mt top`); imprime `Created <id> (rank <n>)`.
- `-b`/`--bottom` — cria a Issue já no fim da fila (mesma semântica do
  `mt bottom`); imprime `Created <id> (rank <n>)`.
- `--no-place` — cria sem a sessão de Encaixe: a Issue fica no Backlog,
  exatamente como antes de o `place` existir.
- `--answers <seq>` — responde à sessão sem interação: um caractere por
  Comparação (`a`, `b`, `i` ou `q`), na ordem.
- `-t` e `-b` juntas, `--no-place` com `-t`/`-b`, ou `--answers` com
  qualquer um desses três → erro de uso (exit 2).

Sem `--no-place` nem posição explícita, `create`/`q` **encaixam** a Issue
recém-criada por Comparações (ver [`mt place`](#mt-place-id)). A sessão só
abre quando há um terminal no **stdout**: em pipe, script ou
`ID=$(mt q "ideia")` a Issue fica no Backlog e o comando nunca espera uma
resposta. O ID/confirmação sai no stdout **antes** das perguntas, que vão
para o stderr — então `q` continua imprimindo só o ID, mesmo se a sessão for
cancelada no meio.

```sh
mt create "urgente" --top
# → Created pkm-0b4c (rank 1)

mt q "ideia" --bottom
# → pkm-1x9d        (entra no fim da fila, saída continua só o ID)

mt create "decidir agora"
# → Created pkm-2k7p
#   (no terminal, antes disso: as Comparações; no stderr)

mt create "ideia crua" --no-place
# → Created pkm-9z1m       (Backlog)
```

### `mt show <id>` e `mt edit <id>`

`show` renderiza a Issue como uma vista estruturada no estilo do `nd show`:
linha de cabeçalho (glyph de status, ID, título em negrito, status
colorido), metadados (Created, Labels e os opcionais só quando set) e o
corpo Markdown renderizado (tema dark/light, wrap ≤ 100). A cor segue a
convenção padrão: `NO_COLOR` desliga, `CLICOLOR=0` desliga,
`CLICOLOR_FORCE` força, senão só quando stdout é TTY — em pipe a vista é a
mesma, sem ANSI. O tema do corpo resolve de `MT_THEME=light|dark`, senão
`COLORFGBG`, senão dark. `edit` abre o arquivo cru no `$EDITOR` (split em
whitespace, o caminho nunca passa por shell); qualquer edição é preservada,
inclusive edições manuais do frontmatter.

```sh
mt show pkm-055
mt show -l pkm-055           # ○ pkm-055  comprar material
mt show -s pkm-055           # título, key, deferral, status e último comentário
mt edit pkm-055              # exige $EDITOR configurado
```

`show -l` (também `--one-line` e `--oneline`) usa exatamente o formato compacto de
`mt list`, sem corpo ou metadados. `show -s` (também `--summary`) mostra somente `Title`,
`Key`, `Deferred` (`yes`/`no`), `Status` e `Last comment` (`-` quando não há
comentário). As flags são mutuamente exclusivas.

### Transições de status: `done`, `close`, `reopen`, `status`

```sh
mt done pkm-055        # status done + completed_at carimbado; close é alias
mt done pkm-055 "comprei o resto da lista"   # fecha e anexa o comentário
mt reopen pkm-055      # open, limpando completed_at e started_at
mt status pkm-055 in_progress   # transição livre, validada contra os status do vault
```

Não há máquina de estados: qualquer status da lista do vault é alcançável
com `status`. Só `done` (terminal, carimba `completed_at`) e `pick-next`
(→ `in_progress`) têm comportamento especial. Status fora da lista do vault
é rejeitado na hora (exit 1) e reportado por `check`.

As três transições (`done`/`close`, `reopen`, `status`) aceitam um
comentário final opcional: os argumentos depois do ID (e do status, no
`status`) são juntados com espaço, como em `mt comment`.

```sh
mt status pkm-055 in_progress "esperando o fornecedor"
mt reopen pkm-055 'faltou o comprovante'
```

O comentário é escrito do mesmo jeito que `mt comment` escreve um — heading
com timestamp, texto, âncora estável — e na **mesma gravação** da transição:
o heading leva o mesmo timestamp de `completed_at`, e o comentário aparece
como `Last comment` no `mt show --summary`. Texto presente mas em branco é
erro de uso (exit 2) — um comentário vazio ficaria para sempre no corpo
append-only. Sem comentário, a invocação é exatamente a de antes.

### `mt defer <id> <quando>`

Adia a Issue até `deferred_until`, deixando-a `open` mas indisponível — ela
volta a ficar disponível sozinha quando `now >= deferred_until` (a Deferral
expira). Para arquivar o lembrete, use `mt undefer`. O horário é preservado.

```sh
mt defer pkm-055 "26-08-20 08:00"    # absoluto: YY-MM-DD HH:MM (hora importa)
mt defer pkm-055 +2d                  # relativo: +2d, +1w, +3h, +1m, +1y
# → pkm-055 deferred until 2026-08-20T08:00
```

Os relativos de duração (`d` dias, `w` semanas, `h` horas) somam uma
duração exata; os de calendário (`m` meses, `y` anos) preservam o dia do
mês alvo, limitado ao último dia quando o mês é mais curto (31/01 +1m →
28/02, ou 29/02 +1y → 28/02).

### `mt undefer [id]`

Arquiva o lembrete de uma Deferral, limpando só o campo `deferred_until`:
Status e Rank ficam intocados. Sem ID, varre o Vault limpando todas as
Deferrais expiradas e imprime `Undeferred <id> (was <datetime>): <título>`
por Issue (zero expiradas = saída vazia, exit 0). Com um ID, limpa uma Issue
específica mesmo com Deferral ainda futura — você mudou de ideia; uma Issue
sem `deferred_until` falha com exit 1.

```sh
mt undefer                 # limpa todas as Deferrais expiradas
mt undefer pkm-055         # limpa só essa (mesmo se futura)
# → Undeferred pkm-055 (was 2026-08-20T08:00): revisar orçamento
```

### `mt dep add <id> <bloqueador>` | `mt dep rm <id> <bloqueador>`

Registra dependências no campo `blocked_by` (mesmo vault, direção única: a
Issue registra quem a bloqueia). Uma Issue está **blocked** enquanto alguma
Issue listada não está `done` — estado computado, não status: não há
transição nem operação de desbloqueio; fechar o bloqueador desbloqueia
sozinho, e reabri-lo rebloqueia.

```sh
mt dep add pkm-002 pkm-001   # pkm-001 bloqueia pkm-002
# → pkm-002 is now blocked by pkm-001

mt dep rm pkm-002 pkm-001
# → pkm-002 is no longer blocked by pkm-001
```

- `dep add` exige que o bloqueador exista no vault e que não seja a própria
  Issue (erros de usuário, exit 1); argumentos malformados são erro de uso
  (exit 2);
- `dep rm` é idempotente — remove referências órfãs (ex.: para uma Issue
  apagada) sem reclamar;
- Issues bloqueadas aparecem com sufixo `[blocked]` no `list` e são puladas
  por `ready` e `pick-next`;
- `mt check` valida as referências: existência no vault, sem auto-bloqueio,
  sem ciclos.

### `mt claim <id> <quem>` | `mt unclaim <id>`

Registra a posse de uma Issue no campo `claimed_by`: uma sessão assumiu o
trabalho **antes** de iniciá-lo. Claim é campo, não status — a Issue mantém
seu status — e claim ativo remove disponibilidade: `ready` não lista e
`pick-next` puloa (ADR-0010). Não confundir com `in_progress`, que significa
que o trabalho começou: claim é "assumida mas não iniciada".

```sh
mt claim pkm-055 pi-sessao-7
# → pkm-055 claimed by pi-sessao-7

mt unclaim pkm-055
# → pkm-055 unclaimed
```

- só Issues `open` podem ser claimadas (claim é reserva, não início);
  claimar `in_progress`/`done`/status customizado é erro de usuário (exit 1);
- o `<quem>` é obrigatório (exit 2 sem ele) — é a única informação que o
  campo existe para guardar; pode ser multi-palavra (argumentos após o ID
  são unidos com espaço simples, como o argumento de tempo do `defer`);
  re-claimar sobrepõe (posse transferida à mão);
- `unclaim` sem claim é erro de usuário (exit 1); funciona em qualquer
  status, inclusive pra limpar claim residual numa Issue `done`;
- Issues claimadas aparecem com sufixo `[claimed]` no `list` e mostram
  `Claimed by:` no `show`;
- `mt done` preserva o claim como histórico; `mt reopen` o limpa — reabrir
  volta ao estado "ninguém pegou";
- `mt check` recusa claim em branco (chamado a mão).

### `mt comment <id> <texto>`

Anexa um comentário à seção `## Comments` da Issue: heading com timestamp,
o texto e uma âncora estável (`<!-- comment: … -->`) por comentário.
Append-only: o corpo existente é preservado byte a byte. Texto em branco é
erro de uso (exit 2) — o comentário vazio ficaria para sempre no arquivo.
As transições de status aceitam o mesmo comentário como argumento final.

```sh
mt comment pkm-055 "comprei metade da lista"
```

```markdown
## Comments
### 2026-08-16T14:05
Comprei metade da lista.
<!-- comment: 4f2b9c1a -->
```

### `mt list`

Lista as Issues na ordem de prioridade: fila (menor Rank primeiro), depois
o Backlog (sem Rank, por `created_at`), com ID como desempate final. Cada
linha é um glyph de status, o ID e o título:

```text
○ pkm-001  primeira
◐ pkm-002  em andamento
○ pkm-003  ideia do backlog
```

`mt` sem comando (após extrair `@bookmark`) é um atalho para
`mt list --status in_progress` contra o vault resolvido — "o que estou
fazendo agora". A saída é estritamente a mesma: mesmas linhas, mesmos
sufixos `[blocked]`/`[defer ...]` e mesmo warning de Rank duplicado no
stderr. Sem Issues `in_progress`, a saída é vazia com exit 0; sem vault
resolvível (`@`, `--vault` ou favorito principal), falha com as instruções
exit 1. Status personalizados nunca aparecem no `mt` bare — a equivalência
é com o status literal `in_progress`. As flags do `list` não sobem pro bare:
`mt --status ...` é erro de uso (exit 2).

Apenas Issues `done` ficam ocultas por padrão; adiadas para o futuro ficam
visíveis, com sufixo `[defer MM-DD HH:MM]` no ano civil local corrente, ou
`[defer YY-MM-DD HH:MM]` nos demais anos. Issues bloqueadas (algum ID de
`blocked_by` não está `done`) ficam visíveis com sufixo `[blocked]` — os dois
sufixos aparecem juntos quando a Issue é adiada e bloqueada. Flags:

- `--all` — mostra também `done`;
- `--status <s>` — filtra por status;
- `--label <l>` — filtra por label, repetível;
- `--deferred` — só as Issues com Deferral futura (`now < deferred_until`),
  na mesma Fila e com a mesma linha e os mesmos sufixos: a vista para revisar
  as datas. É mais um estreitamento — `done` só aparece com `--all` ou
  `--status done`. Deferral expirada (é do `mt overdue`), ausente ou
  malformada fica de fora.

```sh
mt list --deferred                  # as Deferrais futuras, para revisá-las
mt list --deferred --label compras  # só as de uma área
```

Rank duplicado (edição manual) gera `Warning: duplicate rank: 1` no stderr,
antes da listagem. Os glyphs são `○` (open), `◐` (in_progress), `●` (done)
e `?` para status customizados.

### `mt ready` e `mt overdue`

- `ready` — as Issues `open` e disponíveis agora (`now >= deferred_until`,
  nenhum bloqueador não-`done` e sem Claim ativo), na ordem de prioridade
  de `list`;
- `overdue` — o comando de **atenção temporal**: primeiro as Issues com
  Deferral expirada (sufixo `[expirada MM-DD]`), depois as Issues não-`done`
  com `deadline` no passado (sufixo `[deadline MM-DD]`). Os três sufixos usam
  `MM-DD` no ano civil local corrente e `YY-MM-DD` nos demais anos; `[defer]`
  mantém `HH:MM` e os outros dois não exibem hora. Cada grupo segue a ordem
  de prioridade de `list`; uma Issue com os dois sinais aparece uma
  única vez, no grupo das expiradas. Issues `done` ficam de fora; Issues
  blocked aparecem mesmo assim. O Deadline é informativo: não bloqueia nada,
  só aparece aqui.

Ambas respeitam o formato de linha de `list`; sem correspondências, a saída
é vazia com exit 0. O fluxo diário: `mt overdue` → agir ou re-deferir →
`mt undefer`.

### `mt pick-next`

Inicia a próxima Issue disponível: a `open` de menor Rank; sem Issue
rankeada, a mais antiga do Backlog (desempate por ID). Adiadas para o
futuro, bloqueadas (algum bloqueador não-`done`) e com Claim ativo são
puladas. A Issue
escolhida vira `in_progress`, recebe `started_at` e a confirmação mostra o
título (como em `status`/`done`):

```sh
mt pick-next
# → pkm-002 is now in_progress: rank one
```

Várias Issues `in_progress` simultâneas são permitidas.

Sem nada disponível: mensagem clara no stderr e exit 1. Rank duplicado no
vault: recusa com erro (a ambiguidade nunca é resolvida no chute).

### `mt prioritize`

Abre o `$EDITOR` com um buffer das Issues `open` e `in_progress`:

```text
# Edit ranking for this vault
# Reorder lines. Use [P] for prioritized, [ ] for backlog.
# Do not edit issue IDs. Save and close to continue.

[P] pkm-055  <título>
[P] pkm-07r0  <título>
[ ] pkm-5qa8  <título>
```

- Reordenar linhas `[P]` muda a ordem da fila;
- `[ ]` ↔ `[P]` move a Issue entre o Backlog e a fila;
- Ao salvar, os ranks são renormalizados 1..N e só os arquivos cujo rank
  mudou são reescritos (apply in-process, sem subprocesso por item);
  Issues ranqueadas fora da fila (`done`/status customizado) seguem depois,
  em N+1..M na ordem de rank existente — o vault nunca fica com rank
  duplicado;
- Buffer inválido (ID desconhecido/duplicado, linha malformada, Issue não
  priorizável — `done`/status customizado — no buffer) → erro, nada é
  aplicado (exit 1).

### Ajustes rápidos: `top`, `bottom`, `rank`, `unrank`

```sh
mt top pkm-055          # primeira posição da fila
mt bottom pkm-055       # última posição da fila
mt rank pkm-055 3       # insere na posição 3 (1-based)
mt unrank pkm-055       # de volta ao Backlog
```

`create`/`q` aceitam `--top`/`--bottom` para criar a Issue já na fila com a
mesma semântica destes comandos (sem precisar rodá-los em seguida); sem
posição explícita, quem descobre a posição é o Encaixe
([`mt place`](#mt-place-id)).

Como no `prioritize`, a fila é renormalizada e só os arquivos alterados são
reescritos. Posição fora da fila atual → erro (exit 1); posição que não é
inteiro positivo → erro de uso (exit 2).

### `mt place <id>`

Descobre o Rank de uma Issue perguntando, uma Comparação por vez, qual de
duas Issues é mais prioritária:

```text
Which is more prioritized? (1/5)
  a) ○ pkm-055  comprar material
  b) ○ pkm-07r0  revisar orçamento
a (first), b (second) or i (indifferent); q cancels:
```

- A opção `a` é **sempre** a Issue sendo encaixada e `b` a Candidata — a
  Issue que ocupa o meio do intervalo corrente da fila.
- Cada resposta corta o intervalo de ranks pela metade: uma fila de N Issues
  gasta no máximo ⌈log₂(N+1)⌉ Comparações, o mínimo possível para inserir um
  item numa lista já ordenada. O contador `(i/total)` mostra o teto, e a
  sessão pode terminar antes dele.
- `i` (indiferente) deixa a ordem já gravada decidir: a Issue entra logo
  depois daquela Candidata. Não existe empate — Rank é único por vault.
- `q`, Ctrl-C ou o fim da entrada cancelam a sessão: **nada** é escrito
  (exit 1), e a Issue que já estava na fila não se move.
- A lista de referência é a fila: Issues `open`/`in_progress` ranqueadas,
  inclusive adiadas ou bloqueadas (Deferral diz "não agora", não "não
  importa"). Issue no Backlog e Issue `done`/status customizado nunca são
  Candidatas, e uma Issue `done` é recusada de saída.
- Fila sem nenhuma Issue ranqueada → nenhuma Comparação, rank 1.
- A Issue pode já estar na fila: ela sai da lista de referência (ninguém se
  compara consigo mesma) e volta no Ponto de encaixe.
- Vault com Rank duplicado é recusado antes da primeira Comparação
  (`run mt check --fix`): a ordem é ambígua para o `pick-next`, e a sessão
  não pode prometer uma posição que o resto da ferramenta não honra.
- Sem terminal no **stdout** e sem `--answers` o comando falha (exit 1) em
  vez de virar um no-op silencioso — o terminal é o sinal de que há alguém
  para responder.

O Ponto de encaixe é aplicado pelo mesmo plano do `mt rank <id> <n>`: a fila
é renormalizada 1..N, os ranks não-priorizáveis seguem em N+1..M, e só os
arquivos cujo rank mudou são reescritos.

```sh
mt place pkm-055                 # sessão interativa no terminal
mt place pkm-055 --answers ab    # sem interação: a, b, i ou q, na ordem
# → Placed pkm-055 at rank 2
```

`--answers` que não cobre a sessão inteira, ou um caractere que não é
resposta, é erro de uso (exit 2) e nada é aplicado.

### `mt check [--fix]`

Audita a integridade do vault:

- Rank duplicado — **erro** (exit 1), com os IDs envolvidos;
- Lacuna de Rank — **aviso** no stderr (`Warning: rank gap: 2`), não é erro:
  a fila continua não-ambígua;
- YAML/frontmatter malformado — erro, nomeando a Issue;
- Status fora da lista configurada do vault — erro;
- Datetime em formato inválido — erro;
- `blocked_by` — referência a Issue inexistente, auto-bloqueio ou ciclo —
  erro, nomeando os IDs envolvidos.

`--fix` renormaliza os Ranks para 1..N (escrevendo só os arquivos alterados)
e revalida. Vault íntegro: `OK` no stdout, exit 0.

```sh
mt check --vault ~/dev/pkm/.vault
# → OK
```

### `mt bookmark add <nome> <caminho>` | `list` | `rm <nome>`

Gerencia a config global (ver [Configuração global](#configuração-global)).
Nomes são sem `@` (letras, dígitos, `-` e `_`); o `@nome` é a forma de
endereçar nos outros comandos. `rm` do bookmark padrão também limpa o
padrão.

```sh
mt bookmark add pkm ~/dev/pkm/.vault
# → Bookmark pkm added.

mt bookmark list
# → pkm -> ~/dev/pkm/.vault (default)

mt bookmark rm pkm
# → Bookmark pkm removed.
```

O bookmark padrão é definido pela chave `default:` da config global.

### `mt help [comando]`

`mt help` (ou `--help`) mostra a ajuda raiz; `mt help <comando>` mostra a
ajuda do comando. Tópico desconhecido é erro de uso (exit 2). `mt` sem
comando não mostra mais a ajuda: lista as Issues `in_progress` do vault
resolvido (ver [`mt list`](#mt-list)).

### Completação (TAB)

Os comandos que recebem uma issue ID completam as IDs do vault pelo
prefixo digitado (case-insensitive): `mt show dom-ab<TAB>` lista as IDs que
começam com `dom-ab`, e `mt show dom-abk<TAB>` completa `dom-abkg` quando é
única. A resolução do vault é exatamente a dos comandos
(`@bookmark` > `--vault` > prefixo da ID > `default`); prefixo ambíguo ou
sem vault devolvem zero candidatos — o TAB fica mudo e o erro do comando
aparece na execução. `mt dep add|rm <id> <bloqueador><TAB>` completa o
bloqueador no vault do sujeito. Posições que não são ID (`<status>`,
`<when>`, `<n>`, `<text>`) não completam.

O script de completação é gerado pelo próprio `mt` — instale uma vez por
shell, no arquivo de configuração dele:

```sh
# zsh (precisa de compinit — execute uma vez):
# echo "autoload -U compinit; compinit" >> ~/.zshrc
source <(mt completion zsh)                      # sessão atual
mt completion zsh > "${fpath[1]}/_mt"               # permanente

# bash (precisa do pacote bash-completion)
source <(mt completion bash)                     # sessão atual
sudo mt completion bash > /etc/bash_completion.d/mt   # permanente (Linux)

# fish
mt completion fish | source                      # sessão atual
mt completion fish > ~/.config/fish/completions/mt.fish   # permanente
```

## Configuração global

Detectada automaticamente: `$XDG_CONFIG_HOME/mt/config.yaml` ou, sem
`XDG_CONFIG_HOME`, `~/.config/mt/config.yaml`.

```yaml
default: bjd
bookmarks:
  bjd: ~/dev/github.com/Sanmoo/pkm/.vault
  dom: ~/dev/github.com/Sanmoo/dom/.vault
```

- `bookmarks` — mapa `nome → caminho` do vault. O caminho pode começar com
  `~`, expandido na resolução;
- `default` — nome do bookmark usado quando nenhum `@bookmark` ou `--vault`
  é informado.

Gerenciada pelos comandos `mt bookmark add/list/rm`, ou editada à mão.

## Configuração do vault

`mt.yaml` na raiz do vault, criado por `mt init`:

```yaml
prefix: pkm
status: [open, in_progress, done]
```

- `prefix` — prefixo dos IDs das Issues (`pkm-055`). Sem prefixo, `create`
  falha com instruções;
- `status` — lista de status do vault. Vazia/ausente = os padrões
  `open, in_progress, done`. Valida `mt status <id> <status>` e é a lista de
  referência do `mt check`. Status customizados aparecem com glyph `?` no
  `list`.

## Schema da Issue

Uma Issue é um arquivo `issues/<id>.md`:

```markdown
---
title: "[Niver Edu] comprar material de Assaí conforme doc compartilhado"
status: open
labels: [compras, familia]
created_at: 2026-08-15T09:30
rank: 2
deferred_until: 2026-08-20T08:00
deadline: 2026-08-22T18:00
blocked_by: [pkm-042]
---

## Description
## Notes
## Comments
### 2026-08-16T14:05
Comprei metade da lista.
<!-- comment: 4f2b9c1a -->
```

Regras de campo:

- Sempre presentes: `title`, `status`, `labels`, `created_at`;
- Só quando têm valor: `rank`, `deferred_until`, `deadline`, `started_at`,
  `completed_at`, `blocked_by`;
- Sem `id` (o nome do arquivo é a autoridade) e sem `updated_at` (o Git é o
  histórico);
- Datas são `YYYY-MM-DDTHH:MM` naive (sem timezone, sem segundos) — diffs
  mínimos e leitura humana;
- Corpo com apenas `## Description`, `## Notes`, `## Comments`;
- Comentário = heading de timestamp + âncora estável `<!-- comment: <curto> -->`
  (o mesmo formato para `mt comment` e para o comentário de uma transição);

## Exit codes e streams

Convenção de saída do processo — a mesma para todos os comandos:

| Código | Significado | Exemplos |
| --- | --- | --- |
| `0` | sucesso | qualquer comando que cumpriu o que pediu |
| `1` | erro de usuário — comando bem-formado que falhou contra o estado atual | vault indefinido/bookmark desconhecido, Issue não encontrada, status fora da lista do vault, nada disponível em `pick-next`, rank duplicado, edição inválida no `prioritize`, `init` num vault existente |
| `2` | erro de uso — invocação malformada | comando/flag/tópico de help desconhecido, contagem de argumentos errada, argumento malformado (nome de bookmark inválido, posição de rank não inteiro positivo, ID de Issue com separador de caminho, tempo de `defer` não-parseável, comentário em branco, dois `@bookmark`) |

Regras de streams:

- Resultados vão para o **stdout**; erros e avisos vão para o **stderr**;
- Todo erro é impresso como `Error: <mensagem>` no stderr;
- Erros de uso ganham a dica `Run 'mt --help' for usage.` em seguida;
- Avisos (rank duplicado no `list`, lacuna de rank no `check`) também vão
  para o stderr — nunca poluem o stdout.

Essa convenção é coberta por testes de comportamento no e2e
(`e2e/features/smoke.feature` e cenários por comando) e pode ser auditada de
uma vez com `make audit`.

## Desenvolvimento

```sh
make check    # unit + e2e + coverage gate + mutation — o alvo único
make audit    # sonda exit code e stderr de todos os comandos no binário
make build    # bin/mt
```

Testes e seams em [`TESTING.md`](TESTING.md).
