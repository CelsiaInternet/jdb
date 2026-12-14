package agentsguide

import (
	"embed"

	elvisguide "github.com/celsiainternet/elvis/agentsguide"
)

//go:embed JDB.md
var files embed.FS

/**
* Install: Instala JDB.md en .claude/guides/jdb/ del proyecto actual y su bloque en CLAUDE.md y AGENTS.md (con elvis agentsguide.InstallGuide).
* @return error
**/
func Install() error {
	return elvisguide.InstallGuide("jdb", "github.com/celsiainternet/jdb", files, []string{"JDB.md"})
}
