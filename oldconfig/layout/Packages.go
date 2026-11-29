package layout

func EnsureSubPackage(target *Package, parts []string) {
	if len(parts) == 0 {
		return
	}
	if target.SubPackages == nil {
		target.SubPackages = make(map[string]Package)
	}
	name := parts[0]
	child := target.SubPackages[name]
	if child.SubPackages == nil {
		child.SubPackages = make(map[string]Package)
	}
	if child.Variables == nil {
		child.Variables = make(map[string]any)
	}
	EnsureSubPackage(&child, parts[1:])
	target.SubPackages[name] = child
}

func SetPackageVariable(target *Package, parts []string, key string, value any) {
	if len(parts) == 0 {
		if target.Variables == nil {
			target.Variables = make(map[string]any)
		}
		target.Variables[key] = value
		return
	}
	if target.SubPackages == nil {
		target.SubPackages = make(map[string]Package)
	}
	child := target.SubPackages[parts[0]]
	SetPackageVariable(&child, parts[1:], key, value)
	target.SubPackages[parts[0]] = child
}

func ParsePackageSource(packages map[string]Package, parts []string, source string) {
	if len(parts) == 0 {
		return
	}
	name := parts[0]
	pkg := packages[name]
	if len(parts) == 1 {
		ParseSource(source, &pkg)
	} else {
		if pkg.SubPackages == nil {
			pkg.SubPackages = make(map[string]Package)
		}
		ParsePackageSource(pkg.SubPackages, parts[1:], source)
	}
	packages[name] = pkg
}
