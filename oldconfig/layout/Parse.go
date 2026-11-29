package layout

import "strings"

type RawConfig []RawLine

type RawLine struct {
	Content    string
	LineNumber int
}

func StripComment(line string) string {
	quoted := rune(0)
	escaped := false
	for index, char := range line {
		if quoted != 0 {
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
				continue
			}
			if char == quoted {
				quoted = 0
			}
			continue
		}
		if char == '"' || char == '\'' {
			quoted = char
			continue
		}
		if char == '/' && strings.HasPrefix(line[index:], "//") {
			return line[:index]
		}
	}
	return line
}

func ConvertString(file string) RawConfig {
	lines := strings.Split(file, "\n")
	config := make(RawConfig, 0, len(lines))
	for index, line := range lines {
		config = append(config, RawLine{Content: strings.TrimSuffix(line, "\r"), LineNumber: index + 1})
	}
	return config
}

func BlockName(name string) string {
	if index := strings.IndexAny(name, "(<"); index >= 0 {
		name = name[:index]
	}
	return strings.Trim(strings.TrimSpace(name), ".")
}

func ParseSource(source string, target *Package) {
	var sectionPath []string
	for _, raw := range ConvertString(source) {
		line := strings.TrimSpace(StripComment(raw.Content))
		if line == "" || strings.HasPrefix(line, "$include") {
			continue
		}
		switch {
		case line == "}" && len(sectionPath) > 0:
			sectionPath = sectionPath[:len(sectionPath)-1]
		case strings.HasSuffix(line, "{"):
			name := BlockName(strings.TrimSuffix(line, "{"))
			if name != "" {
				sectionPath = append(sectionPath, strings.Split(name, ".")...)
				EnsureSubPackage(target, sectionPath)
			}
		default:
			key, value, ok := SplitAssignment(line)
			if ok && key != "" {
				SetPackageVariable(target, sectionPath, key, ParseAssignmentValue(value, VariableType(key)))
			}
		}
	}
}
