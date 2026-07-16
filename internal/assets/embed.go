package assets

import "embed"

//go:embed resources.yaml tools.yaml
var FS embed.FS
