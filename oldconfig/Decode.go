package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"main/config/include"
	"main/config/layout"
)

var (
	includeBlockPattern = regexp.MustCompile(`(?s)\$include\s*\{([^}]*)\}`)
	includePathPattern  = regexp.MustCompile(`"((?:\\.|[^"\\])*)"|'((?:\\.|[^'\\])*)'`)
)

func FetchConfig(name string) Config {
	config := NewConfig()
	for _, candidate := range configCandidates(name) {
		if _, err := os.Stat(candidate); err != nil {
			if !os.IsNotExist(err) {
				config.Errors = append(config.Errors, fmt.Sprintf("%s: %v", candidate, err))
			}
			continue
		}
		if err := config.Load(candidate); err != nil {
			config.Errors = append(config.Errors, err.Error())
		}
		return config
	}
	return config
}

func configCandidates(name string) []string {
	name = filepath.Clean(name)
	if strings.EqualFold(filepath.Ext(name), ".gsc") {
		return []string{name, filepath.Join("config", filepath.Base(name))}
	}
	return []string{name + ".gsc", filepath.Join("config", filepath.Base(name)+".gsc")}
}

func (config *Config) Load(path string) error {
	if config.Root.SubPackages == nil || config.Root.Variables == nil {
		config.Root = layout.NewPackage()
	}
	if config.Packages == nil {
		config.Packages = make(map[string]layout.Package)
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	return loadFile(absolutePath, config, make(map[string]bool))
}

func LoadFile(path string, config *Config) error {
	return loadFile(path, config, make(map[string]bool))
}

func loadFile(path string, config *Config, visited map[string]bool) error {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if visited[absolutePath] || include.ShouldSkipFile(absolutePath) {
		return nil
	}
	visited[absolutePath] = true

	data, err := os.ReadFile(absolutePath)
	if err != nil {
		return fmt.Errorf("read config %q: %w", absolutePath, err)
	}
	source := string(data)
	for _, block := range includeBlockPattern.FindAllStringSubmatch(source, -1) {
		for _, match := range includePathPattern.FindAllStringSubmatch(block[1], -1) {
			pattern := match[1]
			if pattern == "" {
				pattern = match[2]
			}
			pattern = strings.ReplaceAll(pattern, `\"`, `"`)
			if !filepath.IsAbs(pattern) {
				pattern = filepath.Join(filepath.Dir(absolutePath), pattern)
			}
			matches, err := filepath.Glob(pattern)
			if err != nil {
				return fmt.Errorf("expand include %q from %q: %w", pattern, absolutePath, err)
			}
			sort.Strings(matches)
			for _, match := range matches {
				if err := loadIncludedPath(match, config, visited); err != nil {
					return err
				}
			}
		}
	}

	cleanSource := includeBlockPattern.ReplaceAllString(source, "")
	if include.ClassifyFile(absolutePath) == include.PackageFile {
		layout.ParsePackageSource(config.Packages, packageParts(absolutePath), cleanSource)
		return nil
	}
	layout.ParseSource(cleanSource, &config.Root)
	return nil
}

func loadIncludedPath(path string, config *Config, visited map[string]bool) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect include %q: %w", path, err)
	}
	if !info.IsDir() {
		return loadFile(path, config, visited)
	}
	return filepath.WalkDir(path, func(currentPath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		return loadFile(currentPath, config, visited)
	})
}

func packageParts(path string) []string {
	pathParts := strings.Split(filepath.ToSlash(filepath.Clean(path)), "/")
	packageIndex := -1
	for index, part := range pathParts[:len(pathParts)-1] {
		if strings.EqualFold(part, "packages") {
			packageIndex = index
		}
	}
	var parts []string
	if packageIndex >= 0 {
		parts = append(parts, pathParts[packageIndex+1:len(pathParts)-1]...)
	}
	name := filepath.Base(path)
	name = name[:len(name)-len(".gsc.package")]
	return append(parts, name)
}
