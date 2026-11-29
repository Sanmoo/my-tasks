# Recorrência reaproveita a mesma Issue, com regra de calendário em cron

Parte das Issues de um Vault é rotineira — registrar despesas da semana,
manutenção do carro. A issue #57 propunha um campo `recur` com intervalo
relativo (`1w`, nas unidades do `mt defer`) contado a partir da conclusão, e
deixava regras de calendário fora de escopo. Em sessão de grilling
(grill-with-docs, Q1–Q17) duas decisões saíram diferentes do óbvio.

**A mesma Issue atravessa todos os ciclos.** A alternativa era criar uma
Issue nova por Ocorrência. Escolhemos reaproveitar: `mt done` numa Issue com
`recur` mantém `status: open`, limpa `started_at`, **não** carimba
`completed_at` e define `deferred_until` para a próxima Ocorrência, num
único Comment ("Concluída; próxima ocorrência em …", mais o texto do usuário
quando dado). Rank, labels, `blocked_by` e histórico ficam no mesmo arquivo:
zero arquivos novos, nenhum link ou `blocked_by` quebrado. O preço é que
"done é terminal" deixa de ser absoluto, e `completed_at` não conta
quantas vezes a rotina foi feita — quem conta são os Comments. Encerrar é
explícito: `mt done --stop` fecha normalmente e remove `recur`.
`mt status <id> done` segue transição livre, sem reagendar.

**A regra é de calendário (cron de 5 campos), não um intervalo.** "Uma
semana depois de concluir" não atende o uso real ("todo domingo às 05:00"),
então o escopo original foi invertido: `recur` guarda uma expressão cron
padrão (com os atalhos `@daily`/`@weekly`/`@monthly`), sempre gravada entre
aspas — um `*` inicial é alias em YAML. A próxima Ocorrência é o primeiro
instante da regra estritamente depois de `max(agora, deferred_until)`:
Ocorrências perdidas são puladas, e uma conclusão antecipada conta pelo
ciclo agendado em vez de reaparecer no dia seguinte. O intervalo relativo
não existe ao lado do cron — dois formatos no mesmo campo dobrariam o que
`check` e `done` precisam saber. Limites aceitos do cron: não expressa "a
cada duas semanas" nem "último dia do mês". O parser é
`github.com/robfig/cron/v3` (sem dependências transitivas, já entrega
`Next`), em vez de algumas centenas de linhas próprias para listas, faixas,
passos e a regra de dia-do-mês × dia-da-semana.

`recur` só é definido por `mt edit` — sem flag em `create`/`q` —; `mt check`
valida a expressão, e `mt show` ganha uma linha `Recur:`.
