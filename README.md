# Program Server

Ultra-lightweight Go serverless API for Vercel that serves 14 C programs from an in-memory `map[string]string` via HTTP `GET` requests at `/1` through `/14`.

## Architecture

- **`api/index.go`**: Exports `Handler(w http.ResponseWriter, r *http.Request)` for Vercel's Go serverless runtime. Stores all 14 C programs in `map[string]string` using Go raw string literals (backticks) and writes the exact text with `Content-Type: text/plain; charset=utf-8`.
- **`vercel.json`**: Rewrites `/(.*)` to `/api/index`.
- **`go.mod`**: Standard Go module with zero third-party dependencies.

## Project Structure

```text
program-server/
├── api/
│   ├── index.go
│   └── index_test.go
├── go.mod
├── vercel.json
└── README.md
```

## Local Testing

```bash
go test -v ./...
```

## Deployment to Vercel

```bash
npm i -g vercel
cd program-server
vercel --prod
```

## Usage

### Print a program in the terminal

**Linux / macOS:**
```bash
curl -s https://dsaz.vercel.app/11
```

**Windows PowerShell:**
```powershell
curl.exe -s https://dsaz.vercel.app/11
```

### Copy a program directly to the clipboard

**Windows PowerShell:**
```powershell
curl.exe -s https://dsaz.vercel.app/11 | Set-Clipboard
```

**Linux:**
```bash
curl -s https://dsaz.vercel.app/11 | xclip -selection clipboard
```

**macOS:**
```bash
curl -s https://dsaz.vercel.app/11 | pbcopy
```
