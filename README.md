# Valpero CLI

A command-line tool for [Valpero](https://valpero.com) — check any URL's status and SSL from your terminal, or manage your monitors with an API key.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey)
![Version](https://img.shields.io/badge/version-1.0.0-5b4cf5)

---

## Install

**macOS / Linux**

```bash
curl -sSL https://valpero.com/cli/install.sh | bash
```

**Manual download** — pick a binary from [Releases](https://github.com/valpero/cli/releases):

| Platform | Binary |
|----------|--------|
| macOS (Apple Silicon) | `valpero-darwin-arm64` |
| macOS (Intel) | `valpero-darwin-amd64` |
| Linux x86\_64 | `valpero-linux-amd64` |
| Linux arm64 | `valpero-linux-arm64` |
| Windows x86\_64 | `valpero-windows-amd64.exe` |

---

## Usage

### Check any URL — no account required

```bash
valpero check https://api.myapp.com
valpero check api.myapp.com staging.myapp.com
```

Shows HTTP status, latency, redirects, SSL validity, and days until certificate expiry.

### Manage your monitors

```bash
# Save your API key (one time)
valpero login --token=val_key_xxxxxxxxxxxx

# List all monitors with uptime and response time
valpero monitors

# Dashboard summary
valpero status

# Sign out
valpero logout
```

Get your API key at [Dashboard → API](https://valpero.com/dashboard/api).

---

## Commands

| Command | Description |
|---------|-------------|
| `check <url> [url...]` | HTTP status, latency, SSL for any URL — no login needed |
| `monitors` | List your monitors with uptime % and last response time |
| `status` | Dashboard summary |
| `login --token=<key>` | Save API key to `~/.config/valpero/config.json` |
| `logout` | Remove saved API key |
| `version` | Print version |

---

## Build from source

```bash
git clone https://github.com/valpero/cli
cd cli
go build -o valpero .
```

Requires Go 1.21+.

---

## License

MIT © 2026 Valpero
