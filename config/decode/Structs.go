package decode
import (
	"strings"
)

// decoded
type DConfig struct {
	Package  DPackage
	Root     DPackage
	Packages map[string]DPackage
	Errors   []string
}

type DPackage struct {
	SubPackages map[string]DPackage
	Variables   map[string]any
}

// raw
type RawConfig []RawLine
type RawLine struct {
	Content    string
	LineNumber int
}

// methods
func (Config DConfig) Get(path string) any {
	var Parts = strings.Split(path, ".")
	var Return = Config.Root
	for _, i := range Parts[:len(Parts)-1] {
    	Return = Return.SubPackages[i]
	}
	return Return.Variables[Parts[len(Parts)-1]]
}
