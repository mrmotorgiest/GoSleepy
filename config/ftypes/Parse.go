package ftypes

import "strings"

func ParseSource(source string, target *Package) {
	var sectionPath []string
	for _, raw := range ConvertString(source) {
		var line = strings.TrimSpace(StripComment(raw.Content))
		if line == "" || strings.HasPrefix(line, "$include") {
			continue
		}

		switch {
		case line == "}" && len(sectionPath) > 0:
			sectionPath = sectionPath[:len(sectionPath)-1]

		case strings.HasSuffix(line, "{"):
			var name = strings.TrimSuffix(line, "{")
			name = BlockName(strings.TrimSpace(name))

			if name != "" {
				sectionPath = append(sectionPath, strings.Split(name, ".")...)
				EnsureSubPackage(target, sectionPath)
			}
		default:
			key, value, _ := SplitAssignment(line)
			SetPackageVariable(target, sectionPath, key, ParseAssignmentValue(value, VariableType(key)))
		}
	}
}
