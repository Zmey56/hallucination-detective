// Package cases embeds the detective cases shipped with the game.
package cases

import "embed"

//go:embed *.json
var FS embed.FS
