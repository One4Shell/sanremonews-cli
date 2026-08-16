# sanremonews

CLI per le notizie di SanremoNews.it: titoli per argomento dai feed RSS e
articoli completi. Output stabile JSON pensato sia per il terminale sia per
script e agenti AI. Nessuna API key richiesta: i feed sono pubblici.

## Install

```sh
make build
./bin/sanremonews --help
# oppure per installarlo nel GOPATH:
make install
```

## Usage

```sh
sanremonews topics                        # elenco delle rubriche (e slug)
sanremonews list                          # ultime notizie (tutte)
sanremonews list festival-sanremo         # ultime dal Festival di Sanremo
sanremonews list cronaca --limit 5        # prime 5, rubriche specifiche
sanremonews get https://www.sanremonews.it/2026/08/16/leggi-notizia/...   # testo completo articolo

# ogni comando dati supporta --json:
sanremonews list festival-sanremo --json
```

Slug disponibili: `all`, `cronaca`, `politica`, `eventi`, `sport`,
`attualita`, `sanita`, `solidarieta`, `economia`, `scuola`, `al-direttore`,
`agenda`, `ventimiglia`, `sanremo`, `arma-taggia`, `riva-santo-stefano`,
`festival-sanremo`.

## Configuration

| Env var            | Flag        | Default                   |
|--------------------|-------------|---------------------------|
| `SANREMONEWS_API_URL` | `--api-url` | https://www.sanremonews.it |

Resolution order: flag > environment variable > default.

## Output contract

L'output è una API stabile per le macchine. Ogni comando dati produce JSON con
`--json`, emesso solo su stdout; gli errori sono strutturati su stderr; exit
code: `0` successo, `1` errore runtime/API, `2` errore d'uso, `130` SIGINT.
Nessun ANSI quando stdout non è una TTY o quando `NO_COLOR` è impostato.
Vedi `--help` di ogni comando per la forma JSON esatta.

## Sviluppo

```sh
make test     # go test ./...
make vet      # go vet ./...
make build    # build bin/sanremonews
make cross    # build matrix per linux/darwin/windows
```

## License

MIT