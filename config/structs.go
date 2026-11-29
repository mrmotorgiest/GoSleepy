package config

import (
	"strings"
)

// layout configurations,
// the main struct from where you run commands and get ur variables
type Config struct {
	Root Package
}

type Package struct {
	SubPackages map[string]Package
	Variables   map[string]any
}

// Gets an variable from an path like
// ` package.variable `
func (Config Config) Get(path string) any {
	var Parts = strings.Split(path, ".")
	var Return = Config.Root
	for _, i := range Parts[:len(Parts)-1] {
		Return = Return.SubPackages[i]
	}
	return Return.Variables[Parts[len(Parts)-1]]
}
