package parse

import (
	"fmt"
	"os"
	"path/filepath"
)

func LoadFile() {

}

// parses path, if path is "." or empty it will load config from ~/.config/GoSleepy/main.gsc
func ParsePath(path string) string {
	var NewPath string = path
	if path == "." || path == "" {
		home, _ := os.UserHomeDir()
		NewPath = filepath.Join(home, ".config", "GoSleepy", "main.gsc")
	}

	fmt.Println("config is being loaded from:", NewPath)
	return NewPath
}
