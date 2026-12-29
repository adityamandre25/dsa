### Print a program in the terminal

**Linux / macOS:**
```bash
curl -s https://dsaz.vercel.app/11
```

**Windows PowerShell:**
```powershell
curl.exe -s https://dsaz.vercel.app/11
```

**Python 3 (no `curl` needed):**
```bash
python3 -c "import urllib.request; print(urllib.request.urlopen('https://dsaz.vercel.app/11').read().decode())"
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
