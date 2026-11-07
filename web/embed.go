// Package web holds the browser version of the game: one HTML page, a
// style sheet and a script. The server embeds them, so there is no build step.
//
// The page talks only to its own /api. It loads nothing from other sites and
// stores nothing in the browser: the score lives in memory.
package web

import "embed"

// FS holds the web files.
//
//go:embed index.html style.css app.js
var FS embed.FS
