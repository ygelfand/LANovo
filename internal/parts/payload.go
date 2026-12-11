//go:build payload

package parts

import (
	"embed"
	"io/fs"
)

//go:embed payload
var payload embed.FS

var native fs.FS = payload
