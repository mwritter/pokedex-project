# Pokedex CLI

A terminal-based Pokédex built in Go. Explore regions from the [PokéAPI](https://pokeapi.co/), see which Pokémon appear in each area, try to catch them, and browse your personal collection—all from an interactive REPL.

## Features

- **Interactive REPL** — type commands at a `Pokedex >` prompt
- **World map** — paginate through location areas (`map` / `mapb`)
- **Exploration** — list Pokémon encounters for a named area
- **Catching** — attempt catches with success odds based on base experience
- **Personal Pokédex** — store caught Pokémon in memory and inspect stats
- **HTTP caching** — API responses cached for 5 seconds via a thread-safe in-memory cache (`internal/pokecache`)

## Requirements

- [Go](https://go.dev/dl/) 1.24.2 or newer
- Network access (calls [pokeapi.co](https://pokeapi.co/))

## Quick start

```bash
git clone https://github.com/mwritter/pokedex.git
cd pokedex
go run .
```

Or build a binary:

```bash
go build -o pokedex .
./pokedex
```

## Commands

| Command | Description |
| --- | --- |
| `help` | List available commands |
| `map` | Show the next page of location areas (20 at a time) |
| `mapb` | Go back to the previous page of locations |
| `explore <area>` | List Pokémon found in a location area |
| `catch <pokemon>` | Try to catch a Pokémon by name |
| `inspect <pokemon>` | Show stats for a Pokémon you've caught |
| `pokedex` | List all Pokémon in your collection |
| `exit` | Quit the program |

Command names are case-insensitive. Extra spaces between words are fine.

### Example session

```
Pokedex > help
Pokedex > map
Pokedex > explore canalave-city-area
Pokedex > catch pikachu
Pokedex > inspect pikachu
Pokedex > pokedex
Pokedex > exit
```

Use names as returned by the API (e.g. `canalave-city-area`, `pikachu`). Run `map` until you see an area you want, then `explore` with that exact name.

## Catch mechanics

When you `catch` a Pokémon, the CLI fetches its data from the API and rolls against a chance derived from `base_experience` (rarer / stronger Pokémon are harder to catch, with a minimum 5% success rate). Failed attempts print that the Pokémon escaped; successful catches are stored in your in-session Pokédex.

## Project layout

```
.
├── main.go              # REPL entrypoint
├── command.go           # CLI commands and handlers
├── pokemon_api.go       # PokéAPI client and types
├── repl.go              # Input normalization
└── internal/pokecache/  # TTL cache for HTTP responses
```

## Development

Run tests:

```bash
go test ./...
```

The module path in `go.mod` is `example.com/mwritter/pokedex` (common for coursework). If you publish under GitHub, you can rename it to `github.com/<username>/pokedex` and update the import in `pokemon_api.go`.

## Data

Pokémon and location data © [PokéAPI](https://pokeapi.co/). This project is an educational CLI and is not affiliated with Nintendo or The Pokémon Company.
