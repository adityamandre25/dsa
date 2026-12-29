package handler

import (
	"embed"
	"fmt"
	"net/http"
)

//go:embed programs/*.go
var embeddedPrograms embed.FS

const cacheControlHeader = "public, max-age=86400, s-maxage=31536000, stale-while-revalidate=86400"

var cachedPrograms [13][]byte

func init() {
	for i := 1; i <= 12; i++ {
		data, err := embeddedPrograms.ReadFile(fmt.Sprintf("programs/%d.go", i))
		if err != nil {
			panic(fmt.Sprintf("failed to read embedded program %d: %v", i, err))
		}
		cachedPrograms[i] = data
	}
}

func parseProgramID(path string) (int, bool) {
	if len(path) < 2 || len(path) > 3 || path[0] != '/' {
		return 0, false
	}
	if len(path) == 2 {
		if path[1] >= '1' && path[1] <= '9' {
			return int(path[1] - '0'), true
		}
		return 0, false
	}
	if path[1] == '1' && path[2] >= '0' && path[2] <= '2' {
		return 10 + int(path[2]-'0'), true
	}
	return 0, false
}

// Handler serves embedded programs at /1 through /12.
func Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id, ok := parseProgramID(r.URL.Path)
	if !ok || cachedPrograms[id] == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", cacheControlHeader)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(cachedPrograms[id])
}
