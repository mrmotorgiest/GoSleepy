package debug

import (
	"fmt"
	"sort"
	"strings"

	"main/config"
)

// sloppy code
func SortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func PrintConfig(conf config.Config) {
	var b strings.Builder

	var write func(config.Package, string)
	write = func(pkg config.Package, indent string) {
		for _, n := range SortedKeys(pkg.Variables) {
			fmt.Fprintf(&b, "%s%s = %#v\n", indent, n, pkg.Variables[n])
		}
		for _, n := range SortedKeys(pkg.SubPackages) {
			fmt.Fprintf(&b, "%s%s\n", indent, n)
			write(pkg.SubPackages[n], indent+"  ")
		}
	}

	write(conf.Root, "")
	for _, n := range SortedKeys(conf.Packages) {
		fmt.Fprintln(&b, n)
		write(conf.Packages[n], "  ")
	}
	for _, err := range conf.Errors {
		fmt.Fprintf(&b, "config error: %s\n", err)
	}
	fmt.Print(b.String())
}
