# Reddit Niche Scanner 🔍

Scan Reddit subreddits for pain points, tool complaints, and app opportunities. Built with Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI.

## Install

```bash
go install github.com/allen-hsu/reddit-scanner@latest
```

Or build from source:

```bash
git clone https://github.com/allen-hsu/reddit-scanner.git
cd reddit-scanner
go build -o reddit-scanner .
```

## Usage

### Interactive TUI mode

```bash
# Scan subreddits with interactive navigation
reddit-scanner scan r/bartenders r/HVAC r/Locksmith

# Search within subs
reddit-scanner scan r/bartenders -q "checklist OR routine OR closing"

# Only show posts with pain signals
reddit-scanner scan r/plumbing -p month --pain-only
```

**TUI controls:**
- `↑↓` / `jk` — navigate posts
- `Enter` / `Space` — expand/collapse comments
- `o` — open post in browser
- `p` — toggle pain-only filter
- `q` / `Esc` — quit

### Plain text mode (for piping)

```bash
reddit-scanner scan r/hairstylist r/Barber --plain --pain-only --comments
```

### Browse suggested niches

```bash
reddit-scanner suggest
```

## How it works

1. Fetches top/search posts from specified subreddits via Reddit's JSON API
2. Analyzes each post for **pain signals** (hate, frustrated, spreadsheet, nightmare...) and **tool signals** (software, app, CRM, booking...)
3. Scores and ranks posts by signal strength + engagement
4. Displays results with color-coded badges: 🔴 PAIN / 🔧 TOOL

## Options

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--query` | `-q` | | Search query within subreddits |
| `--period` | `-p` | `week` | Time period: day/week/month/year |
| `--min-ups` | | `5` | Minimum upvotes |
| `--limit` | | `20` | Posts per subreddit |
| `--pain-only` | | `false` | Only show posts with pain signals |
| `--comments` | | `false` | Fetch top comments (plain mode) |
| `--plain` | | `false` | Plain text output (no TUI) |

## License

MIT
