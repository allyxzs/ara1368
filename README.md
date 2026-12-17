# ARA 1368 — Popular Festival Explorer

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1368 logo">

**Every shared trait is a road between celebrations.** A local, private
celebration map: the festivals you describe become glowing nodes around a
bonfire-orange map, and every line is a trait they share — music, dance,
bonfire, water, whatever labels you choose.

## What it does

- Builds a graph from festivals `{name, month, region, traits[]}`: two
  festivals are connected when they share at least one trait, and the edge
  lists exactly which traits are shared.
- Ranks festivals by degree (how many others they connect to) and finds the
  most connected one — the hub.
- Finds connected groups (components); a festival sharing nothing with the
  rest sits alone in its own group.
- Surfaces "curiosities": rare traits that appear in exactly one festival
  of the supplied data.
- Finds the shortest path (BFS) between two festivals through shared traits.
- Web UI in English, Portuguese and Spanish (selector, preference saved,
  English by default) with a clickable celebration map, detail panel,
  rare-trait chips and a path finder.

The demo uses **fictional, invented festivals** (reference date 2026-12-17).
It makes no claim about any real celebration.

## Demo

```console
$ ./bin/ara1368 demo
ARA 1368 — Popular Festival Explorer (fictional demo, 2026-12-17)
- Emberfall Gathering      month  6  Highlands    degree 6  [bonfire, dance, music, sweets]
- Masked Street Parade     month  2  Old Town     degree 5  [costumes, dance, masks, music]
- Harvest Moon Fair        month  9  Plains       degree 4  [crafts, dance, harvest, sweets]
- Drum Circle Solstice     month 12  Highlands    degree 4  [bonfire, dance, drums]
- Boat Blessing Day        month  8  Coast        degree 3  [boats, music, water]
- River Lantern Night      month  8  Riverbank    degree 3  [boats, lanterns, music, water]
- Sweet Corn Festival      month  6  Plains       degree 3  [bonfire, harvest, sweets]
- Kite Hill Celebration    month  4  Hillcrest    degree 0  [kites, picnic, wind]
most connected: Emberfall Gathering (degree 6) · 14 connections · 2 groups
rare traits (curiosities from the data): costumes (Masked Street Parade), crafts (Harvest Moon Fair), drums (Drum Circle Solstice), kites (Kite Hill Celebration), lanterns (River Lantern Night), masks (Masked Street Parade), picnic (Kite Hill Celebration), wind (Kite Hill Celebration)
path: River Lantern Night -> Emberfall Gathering -> Drum Circle Solstice
Connections derive only from the traits supplied; this is not an ethnographic source and asserts no real origin or historical relation between festivals.
```

![print](assets/print.png)

![chart](assets/grafico.svg)

## How to run

Requires Go 1.22+ (standard library only, zero dependencies).

```sh
./bin/ara1368 demo                                  # fictional demo
./bin/ara1368 explore exemplo/festas.json           # your own data
./bin/ara1368 explore exemplo/festas.json --lang pt # en | pt | es
./bin/ara1368 grafico assets/grafico.svg            # regenerate the chart
./bin/ara1368 serve                                 # http://127.0.0.1:13680
./bin/ara1368 --version
make check                                          # tests + chart diff + demo + example
```

Input format (`exemplo/festas.json`): `{"festivals":[{"name":"...","month":6,
"region":"...","traits":["bonfire","music"]}],"from":"...","to":"..."}` —
`from`/`to` are optional and ask for the shortest path.

## API (local only, 127.0.0.1:13680)

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1368","porta":13680}` |
| `GET /api/demo` | Full graph summary of the fictional demo |
| `POST /api/explore` | Body as above; returns edges, degrees, components, hub, rare traits and path |

## Tests

```sh
make test   # go vet + go test ./... -count=1
```

Tests cover the graph core (edges, hub, components, rare traits, BFS path,
no-path, trait normalization, validation), the HTTP API, the trilingual UI
(same i18n key set in EN/PT/ES, language selector, saved preference) and
that the three READMEs exist and link to each other.

## Privacy

Everything runs on your machine. The server binds only to `127.0.0.1:13680`;
there is no cloud, no CDN, no telemetry and no external request. Your
festival data never leaves the computer.

## Honest limits

This agent explores **only the data you supply**: connections derive solely
from the trait labels in the input. It is **not an ethnographic source** and
asserts no real origin, meaning or historical relation between festivals —
a line on the map means "these two entries share a label you gave them",
nothing more. The demo festivals are invented examples.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
