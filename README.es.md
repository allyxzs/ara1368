# ARA 1368 — Explorador de Fiestas Populares

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo ARA 1368">

**Cada rasgo compartido es un camino entre celebraciones.** Un mapa de
celebraciones local y privado: las fiestas que describes se vuelven nodos
brillantes en un mapa naranja hoguera, y cada línea es un rasgo compartido
— música, danza, hoguera, agua, las etiquetas que elijas.

## Qué hace

- Construye un grafo desde fiestas `{name, month, region, traits[]}`: dos
  fiestas se conectan cuando comparten al menos un rasgo, y la arista lista
  exactamente qué rasgos se comparten.
- Ordena las fiestas por grado (con cuántas otras se conectan) y encuentra
  la más conectada — el hub.
- Encuentra los grupos conexos (componentes); una fiesta que no comparte
  nada con el resto queda sola en su grupo.
- Muestra "curiosidades": rasgos raros que aparecen en exactamente una
  fiesta de los datos aportados.
- Encuentra el camino más corto (BFS) entre dos fiestas por los rasgos
  compartidos.
- Interfaz web en inglés, portugués y español (selector, preferencia
  guardada, inglés por defecto) con mapa de celebraciones clicable, panel
  de detalle, chips de rasgos raros y buscador de camino.

La demo usa **fiestas ficticias e inventadas** (fecha de referencia
2026-12-17). No afirma nada sobre ninguna celebración real.

## Demo

```console
$ ./bin/ara1368 demo --lang es
ARA 1368 — Explorador de Fiestas Populares (demo ficticia, 2026-12-17)
- Emberfall Gathering      mes  6  Highlands    grado 6  [bonfire, dance, music, sweets]
- Masked Street Parade     mes  2  Old Town     grado 5  [costumes, dance, masks, music]
- Harvest Moon Fair        mes  9  Plains       grado 4  [crafts, dance, harvest, sweets]
- Drum Circle Solstice     mes 12  Highlands    grado 4  [bonfire, dance, drums]
- Boat Blessing Day        mes  8  Coast        grado 3  [boats, music, water]
- River Lantern Night      mes  8  Riverbank    grado 3  [boats, lanterns, music, water]
- Sweet Corn Festival      mes  6  Plains       grado 3  [bonfire, harvest, sweets]
- Kite Hill Celebration    mes  4  Hillcrest    grado 0  [kites, picnic, wind]
más conectada: Emberfall Gathering (grado 6) · 14 conexiones · 2 grupos
rasgos raros (curiosidades de los datos): costumes (Masked Street Parade), crafts (Harvest Moon Fair), drums (Drum Circle Solstice), kites (Kite Hill Celebration), lanterns (River Lantern Night), masks (Masked Street Parade), picnic (Kite Hill Celebration), wind (Kite Hill Celebration)
camino: River Lantern Night -> Emberfall Gathering -> Drum Circle Solstice
Las conexiones derivan solo de los rasgos aportados; no es una fuente etnográfica ni afirma origen o relación histórica real entre fiestas.
```

![print](assets/print.png)

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```sh
./bin/ara1368 demo                                  # demo ficticia
./bin/ara1368 explore exemplo/festas.json           # tus datos
./bin/ara1368 explore exemplo/festas.json --lang es # en | pt | es
./bin/ara1368 grafico assets/grafico.svg            # regenera el gráfico
./bin/ara1368 serve                                 # http://127.0.0.1:13680
./bin/ara1368 --version
make check                                          # pruebas + diff del gráfico + demo + ejemplo
```

Formato de entrada (`exemplo/festas.json`): `{"festivals":[{"name":"...",
"month":6,"region":"...","traits":["bonfire","music"]}],"from":"...",
"to":"..."}` — `from`/`to` son opcionales y piden el camino más corto.

## API (solo local, 127.0.0.1:13680)

| Ruta | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1368","porta":13680}` |
| `GET /api/demo` | Resumen completo del grafo de la demo ficticia |
| `POST /api/explore` | Cuerpo como arriba; devuelve aristas, grados, componentes, hub, rasgos raros y camino |

## Pruebas

```sh
make test   # go vet + go test ./... -count=1
```

Las pruebas cubren el núcleo del grafo (aristas, hub, componentes, rasgos
raros, camino BFS, sin camino, normalización de rasgos, validación), la
API HTTP, la interfaz trilingüe (mismo conjunto de claves i18n en EN/PT/ES,
selector de idioma, preferencia guardada) y que los tres README existen y
se enlazan entre sí.

## Privacidad

Todo corre en tu máquina. El servidor escucha solo en `127.0.0.1:13680`;
sin nube, sin CDN, sin telemetría y sin peticiones externas. Tus datos de
fiestas nunca salen de la computadora.

## Límites honestos

Este agente explora **solo los datos que aportas**: las conexiones derivan
únicamente de las etiquetas de rasgos de la entrada. **No es una fuente
etnográfica** ni afirma origen, significado o relación histórica real
entre fiestas — una línea en el mapa significa "estas dos entradas
comparten una etiqueta que les diste", nada más. Las fiestas de la demo son
ejemplos inventados.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
