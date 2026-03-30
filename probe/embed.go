package probe

import "embed"

//go:embed all:dist
//go:embed openclaw.plugin.json
//go:embed package.json
var DistFS embed.FS
