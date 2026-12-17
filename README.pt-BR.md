# ARA 1368 — Explorador de Festas Populares

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo ARA 1368">

**Cada traço compartilhado é uma estrada entre celebrações.** Um mapa de
celebrações local e privado: as festas que você descreve viram nós
brilhantes num mapa laranja-fogueira, e cada linha é um traço compartilhado
— música, dança, fogueira, água, os rótulos que você escolher.

## O que faz

- Monta um grafo a partir de festas `{name, month, region, traits[]}`: duas
  festas se conectam quando compartilham ao menos um traço, e a aresta
  lista exatamente quais traços são compartilhados.
- Ordena as festas por grau (com quantas outras se conectam) e encontra a
  mais conectada — o hub.
- Encontra os grupos conexos (componentes); uma festa que não compartilha
  nada com o resto fica sozinha no seu grupo.
- Mostra "curiosidades": traços raros que aparecem em exatamente uma festa
  dos dados fornecidos.
- Encontra o caminho mais curto (BFS) entre duas festas pelos traços
  compartilhados.
- Interface web em inglês, português e espanhol (seletor, preferência
  salva, inglês padrão) com mapa de celebrações clicável, painel de
  detalhe, chips de traços raros e buscador de caminho.

A demo usa **festas fictícias e inventadas** (data de referência
2026-12-17). Não afirma nada sobre nenhuma celebração real.

## Demo

```console
$ ./bin/ara1368 demo --lang pt
ARA 1368 — Explorador de Festas Populares (demo fictícia, 2026-12-17)
- Emberfall Gathering      mês  6  Highlands    grau 6  [bonfire, dance, music, sweets]
- Masked Street Parade     mês  2  Old Town     grau 5  [costumes, dance, masks, music]
- Harvest Moon Fair        mês  9  Plains       grau 4  [crafts, dance, harvest, sweets]
- Drum Circle Solstice     mês 12  Highlands    grau 4  [bonfire, dance, drums]
- Boat Blessing Day        mês  8  Coast        grau 3  [boats, music, water]
- River Lantern Night      mês  8  Riverbank    grau 3  [boats, lanterns, music, water]
- Sweet Corn Festival      mês  6  Plains       grau 3  [bonfire, harvest, sweets]
- Kite Hill Celebration    mês  4  Hillcrest    grau 0  [kites, picnic, wind]
mais conectada: Emberfall Gathering (grau 6) · 14 conexões · 2 grupos
traços raros (curiosidades dos dados): costumes (Masked Street Parade), crafts (Harvest Moon Fair), drums (Drum Circle Solstice), kites (Kite Hill Celebration), lanterns (River Lantern Night), masks (Masked Street Parade), picnic (Kite Hill Celebration), wind (Kite Hill Celebration)
caminho: River Lantern Night -> Emberfall Gathering -> Drum Circle Solstice
As conexões derivam só dos traços fornecidos; não é fonte etnográfica nem afirma origem ou relação histórica real entre festas.
```

![print](assets/print.png)

![gráfico](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara1368 demo                                  # demo fictícia
./bin/ara1368 explore exemplo/festas.json           # seus dados
./bin/ara1368 explore exemplo/festas.json --lang pt # en | pt | es
./bin/ara1368 grafico assets/grafico.svg            # regenera o gráfico
./bin/ara1368 serve                                 # http://127.0.0.1:13680
./bin/ara1368 --version
make check                                          # testes + diff do gráfico + demo + exemplo
```

Formato de entrada (`exemplo/festas.json`): `{"festivals":[{"name":"...",
"month":6,"region":"...","traits":["bonfire","music"]}],"from":"...",
"to":"..."}` — `from`/`to` são opcionais e pedem o caminho mais curto.

## API (só local, 127.0.0.1:13680)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1368","porta":13680}` |
| `GET /api/demo` | Resumo completo do grafo da demo fictícia |
| `POST /api/explore` | Corpo como acima; retorna arestas, graus, componentes, hub, traços raros e caminho |

## Testes

```sh
make test   # go vet + go test ./... -count=1
```

Os testes cobrem o núcleo do grafo (arestas, hub, componentes, traços
raros, caminho BFS, sem caminho, normalização de traços, validação), a API
HTTP, a interface trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES,
seletor de idioma, preferência salva) e que os três READMEs existem e se
linkam.

## Privacidade

Tudo roda na sua máquina. O servidor escuta só em `127.0.0.1:13680`; sem
nuvem, sem CDN, sem telemetria e sem requisição externa. Seus dados de
festas nunca saem do computador.

## Limites honestos

Este agente explora **apenas os dados que você fornece**: as conexões
derivam só dos rótulos de traços da entrada. **Não é fonte etnográfica**
nem afirma origem, significado ou relação histórica real entre festas —
uma linha no mapa significa "estas duas entradas compartilham um rótulo que
você deu a elas", nada além disso. As festas da demo são exemplos
inventados.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
