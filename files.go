package localops

import "embed"

//go:embed labs/*.json runtime/Dockerfile
var Files embed.FS
