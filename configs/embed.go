// Package configs provides the reference server configuration files.
package configs

import "embed"

//go:embed local/storage.xml r2/storage.xml
var Files embed.FS
