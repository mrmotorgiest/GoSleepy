package config

import (
	"os"
	"path/filepath"
)

// Loads the config from path,
// Always looks for main.gsc
func (Config Config) Load(path string) {
	if path == "DEFAULT" {
		path = DefaultPath()
	}
	var config = Config{
		Root: Package{Variables: make(map[string]any), SubPackages: make(map[string]Package)},
	} // dont remove otherwise itll brake for some reason

	var absolutePath, _ = filepath.Abs(path)
	LoadFile(absolutePath, &config)
}

func DefaultPath() string {
	var path = filepath.Join(os.Getenv("HOME"), ".config", "GoSleepy")
	path = filepath.Join(path, "main.gsc")
	return path
}
