package programserver

import "embed"

//go:embed programs/*.go
var Programs embed.FS
