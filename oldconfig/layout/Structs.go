package layout

type Package struct {
	SubPackages map[string]Package
	Variables   map[string]any
	Style       Style
}

type Style struct{}

func NewPackage() Package {
	return Package{
		SubPackages: make(map[string]Package),
		Variables:   make(map[string]any),
	}
}
