package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Loads the config from path,
// Always looks for main.gsc
func (Config Config) Load(path string) {
	path = GetPath(path)
}

func GetPath(path string) string {
	var NewPath string = path
	if path == "." {
		home, _ := os.UserHomeDir()
		NewPath = filepath.Join(home, ".config", "GoSleepy", "main.gsc")
	}
	fmt.Println(NewPath)
	return NewPath
}

// decode
//
