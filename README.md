# Program Server

Ultra-lightweight Go serverless application for Vercel that serves 12 static source-code files (`programs/1.go` – `programs/12.go`) via HTTP `GET` requests at `/1` through `/12`.

## Architecture

- **Embedded Assets (`embed.go`)**: Uses `//go:embed programs/*.go` to bundle all 12 files directly into the compiled binary. No runtime filesystem access.
- **Serverless Handler (`api/index.go`)**: Exports `Handler(w http.ResponseWriter, r *http.Request)` per Vercel's Go serverless function convention.
- **Routing (`vercel.json`)**: Rewrites all incoming paths (`/(.*)`) to `/api/index`.
- **Zero-Allocation Hot Path**: Embedded files are loaded once at `init()` into a fixed-size array (`[13][]byte`) and written directly with `Content-Type: text/plain; charset=utf-8`.
- **Caching Strategy**: Sets `Cache-Control: public, max-age=86400, s-maxage=31536000, stale-while-revalidate=86400`. Vercel's CDN edge caches responses for 1 year (`s-maxage=31536000`) and automatically purges the edge cache on new deployments, while clients revalidate after 1 day (`max-age=86400`).
- **Security & Error Handling**:
  - `GET` only (`405 Method Not Allowed` with `Allow: GET` for other methods).
  - Strict ID parsing (`/1`–`/12` only) prevents path traversal and returns `404 Not Found` for invalid IDs or routes.

## Project Structure

```text
program-server/
├── api/
│   ├── index.go
│   └── index_test.go
├── programs/
│   ├── 1.go
│   ├── 2.go
│   ├── ...
│   └── 12.go
├── embed.go
├── go.mod
├── vercel.json
└── README.md
```

## Local Testing

Run the unit tests (verifies all 12 endpoints, exact file contents, headers, invalid routes, path traversal attempts, and unsupported HTTP methods):

```bash
go test -v ./api
```

## Deployment to Vercel

1. Install the Vercel CLI (if not already installed):
   ```bash
   npm i -g vercel
   ```
2. Deploy from the `program-server/` directory:
   ```bash
   cd program-server
   vercel
   ```
3. Deploy to production:
   ```bash
   vercel --prod
   ```

Alternatively, connect the repository to Vercel and set the **Root Directory** to `program-server`.

---

## Installing `curl`

### Ubuntu / Debian
```bash
sudo apt update && sudo apt install -y curl
```

### Windows
- **Windows 10 / 11**: `curl.exe` is built in. Always use `curl.exe` in PowerShell (because `curl` is an alias for `Invoke-WebRequest` in Windows PowerShell).
- **Via winget** (to install/update):
  ```powershell
  winget install cURL.cURL
  ```

---

## `curl` Examples

Replace `https://your-app.vercel.app` with your deployed Vercel URL.

### 1. Print a program in the terminal

**Linux / macOS / Git Bash:**
```bash
curl -s https://your-app.vercel.app/1
```

**Windows PowerShell:**
```powershell
curl.exe -s https://your-app.vercel.app/1
```

**Check response headers:**
```bash
curl -i https://your-app.vercel.app/1
```

### 2. Copy a program directly to the clipboard

**Windows PowerShell:**
```powershell
curl.exe -s https://your-app.vercel.app/1 | Set-Clipboard
```
*(Or using `clip.exe` in CMD/PowerShell: `curl.exe -s https://your-app.vercel.app/1 | clip`)*

**macOS:**
```bash
curl -s https://your-app.vercel.app/1 | pbcopy
```

**Linux (X11 - using `xclip`):**
```bash
sudo apt install -y xclip   # if not installed
curl -s https://your-app.vercel.app/1 | xclip -selection clipboard
```

**Linux (X11 - using `xsel`):**
```bash
sudo apt install -y xsel    # if not installed
curl -s https://your-app.vercel.app/1 | xsel --clipboard --input
```

**Linux (Wayland - using `wl-clipboard`):**
```bash
sudo apt install -y wl-clipboard   # if not installed
curl -s https://your-app.vercel.app/1 | wl-copy
```
