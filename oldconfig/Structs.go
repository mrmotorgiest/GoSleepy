package config

import (
	"strings"

	"main/config/layout"
)

// layout configurations,
// the main struct from where you run commands and get ur variables
type Config struct {
	Root     layout.Package
	Packages map[string]layout.Package
	Errors   []string
}

type Package = layout.Package
type Style = layout.Style

// Gets an variable from an path like
// ` package.variable `
func (config Config) Get(path string) any {
	parts := strings.Split(strings.Trim(path, "."), ".")
	if len(parts) == 0 || parts[0] == "" {
		return nil
	}

	pkg := config.Root
	if _, exists := pkg.SubPackages[parts[0]]; !exists {
		if packageRoot, exists := config.Packages[parts[0]]; exists {
			pkg = packageRoot
			parts = parts[1:]
		}
	}

	if len(parts) == 0 {
		return pkg
	}
	for _, part := range parts[:len(parts)-1] {
		child, exists := pkg.SubPackages[part]
		if !exists {
			return nil
		}
		pkg = child
	}
	return pkg.Variables[parts[len(parts)-1]]
}
