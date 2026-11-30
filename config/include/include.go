package include

import (
	"regexp"

	"main/config"
)

var InBlock = regexp.MustCompile(`(?s)\$include\s*\{([^}]*)\}`)
var InString = regexp.MustCompile(`"((?:\\.|[^"\\])*)"|'((?:\\.|[^'\\])*)'`)

// loads an singular file
func LoadFile(path string, config *config.Config) {

}

// gets files from directories like "path/*"
// and loads them one by one
func LoadIncludedPath(path string, config *config.Config) {
}
