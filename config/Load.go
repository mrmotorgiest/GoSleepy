package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Loads the config from path,
// Always looks for main.gsc. Always prints out debug info.
func (Config Config) Load(path string) {
	path = ParsePath(path)
}

// parses path, if path is "." or empty it will load config from ~/.config/GoSleepy/main.gsc
func ParsePath(path string) string {
	var NewPath string = path
	if path == "." || path == "" {
		fmt.Println("config is being loaded from default path")

		home, _ := os.UserHomeDir()
		NewPath = filepath.Join(home, ".config", "GoSleepy", "main.gsc")
	}
	return NewPath
}
