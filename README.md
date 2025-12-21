# Cube Analyzer

A CLI tool to analyze your MTG collection from ManaBox and find valuable cards that are **NOT** in any of your selected CubeCobra cubes. Perfect for discovering expensive cards sitting unused in your collection!

## Features

- Parse ManaBox CSV exports
- Query CubeCobra for cube card lists
- Fetch current card prices from Scryfall API
- Filter to show cards IN and NOT in any of your cubes
- Filter cards by minimum price threshold
- Multi-level sorting: Price → Color → Rarity → Alphabetical
- Support for multiple currencies (USD, EUR, TIX)
- Display color identity and rarity for each card
- Export to Deckbox format with tradelist support
- Find missing cards from cubes (cards you don't own)
- Organized output directory structure

## Installation

### Prerequisites

- Go 1.25 or later

### Build from source

```bash
# Build main analyzer
go build -o cube-analyzer

# Build deckbox converter
cd deckbox-converter && go build -o deckbox-converter && cd ..

# Build missing-cards finder
cd missing-cards && go build -o missing-cards && cd ..
```

## Usage

### Basic Command

```bash
./cube-analyzer -collection <path-to-manabox-csv> -cubes <cube-urls>
```

### Flags

- `-collection` (required): Path to your ManaBox CSV export file
- `-cubes` (required): Comma-separated list of CubeCobra URLs or cube IDs
- `-min-price` (optional): Minimum card price filter (default: 0.0)
- `-currency` (optional): Currency for prices: `usd`, `eur`, or `tix` (default: `usd`)

### Examples

#### Basic usage - Find all unused cards

```bash
./cube-analyzer \
  -collection my_collection.csv \
  -cubes "https://cubecobra.com/cube/overview/vintage450,https://cubecobra.com/cube/overview/legacy360"
```

This shows all cards in your collection that are NOT in either of those cubes.

#### Find unused cards worth at least $10

```bash
./cube-analyzer \
  -collection my_collection.csv \
  -cubes "https://cubecobra.com/cube/overview/vintage450" \
  -min-price 10.0
```

Great for finding expensive cards you forgot about!

#### Use cube IDs directly

```bash
./cube-analyzer \
  -collection my_collection.csv \
  -cubes "vintage450,legacy360,modern540"
```

#### Use EUR currency

```bash
./cube-analyzer \
  -collection my_collection.csv \
  -cubes "vintage450" \
  -currency eur \
  -min-price 5.0
```

### Finding Missing Cards

Find cards from your cubes that you don't own yet:

```bash
./missing-cards/missing-cards -collections "Collection1.csv,Collection2.csv,Collection3.csv" -cubes "cube1,cube2" -format text
```

#### Flags

- `-collections` (required): Comma-separated list of collection CSV paths
- `-cubes` (required): Comma-separated list of CubeCobra URLs or cube IDs
- `-format` (optional): Output format - `text`, `manabox`, or `deckbox` (default: `text`)

#### Output

- Per-cube files: `{cubeID}_missing.txt` (or `.csv` for manabox/deckbox formats)
- Combined file: `all_cubes_missing.txt` with deduplicated cards across all cubes

### Converting to Deckbox Format

Convert any CSV to Deckbox format:

```bash
./deckbox-converter/deckbox-converter input.csv
```

Creates `input_deckbox.csv` ready for Deckbox import.

**Note**: Files with `$1min` in the name will automatically mark cards for tradelist.

## Exporting from ManaBox

1. Open ManaBox app
2. Go to your collection
3. Tap the menu icon (three dots)
4. Select "Export"
5. Choose "CSV" format
6. Save the file and use it with this tool

The CSV should have at minimum a "Name" column. Additional columns like "Set Code", "Collector Number", "Scryfall ID", "Foil", "Quantity", and "Rarity" will be used if present.

**Important**: For accurate pricing of specific printings, include either:
- **Scryfall ID** (most accurate), OR
- **Set Code + Collector Number** (e.g., "LEA" + "232")

Without these, the tool uses fuzzy name matching which may return prices for a different printing.

## Output

The tool creates organized output in the `output/` directory:

### Analysis Results (`output/analysis/`)
CSV files showing cards IN and NOT in your cubes:
- `{collection}_in_cubes_$1min.csv` - Cards worth $1+ that are in cubes
- `{collection}_in_cubes_all.csv` - All cards that are in cubes
- `{collection}_not_in_cubes_$1min.csv` - Cards worth $1+ NOT in cubes
- `{collection}_not_in_cubes_all.csv` - All cards NOT in cubes

### Deckbox Export (`output/deckbox/`)
Ready-to-import Deckbox CSV files:
- `{collection}_not_in_cubes_$1min_deckbox.csv` - With tradelist enabled
- `{collection}_not_in_cubes_all_deckbox.csv` - All cards for inventory

### Cards Without Pricing (`output/no_price/`)
Text files listing cards that couldn't be priced on Scryfall:
- `{collection}_no_price.txt`

### Missing Cards (current directory)
Shopping lists for cards you don't own:
- `{cubeID}_missing.txt` - Per-cube missing cards
- `all_cubes_missing.txt` - Deduplicated list across all cubes

All CSV files are sorted by:
1. **Price** (highest first)
2. **Color** (Colorless, White, Blue, Black, Red, Green, Multicolor)
3. **Rarity** (Mythic, Rare, Uncommon, Common)
4. **Alphabetical** by name

## Accurate Printing Prices

The tool fetches prices for your **specific card printings** using a priority system:

1. **Scryfall ID** (if available in CSV) - Most accurate, matches exact card
2. **Set Code + Collector Number** (if both available) - Matches specific printing
3. **Fuzzy name search** (fallback) - May return different printing

For best results, ensure your ManaBox export includes either Scryfall IDs or both Set Code and Collector Number columns.

## Known Limitations

- **Global cube percentage**: CubeCobra doesn't provide a public API for global card inclusion statistics, so this feature is currently not implemented. The tool focuses on your selected cubes.
- **Rate limiting**: The tool respects Scryfall's rate limits (50-100ms between requests), so analyzing large collections may take some time.
- **Price accuracy**: Prices are fetched in real-time from Scryfall and should be current, but always verify important values.

## API Credits

This tool uses the following free APIs:
- [Scryfall](https://scryfall.com/) - MTG card database and pricing
- [CubeCobra](https://cubecobra.com/) - Cube card lists

## License

MIT License - feel free to modify and distribute as needed.
