package config
import (
	"os"
	"path/filepath"

	"main/config/decode"
	"main/config/debug/errors"
)

func FetchConfig(path string) decode.DConfig {
	if path == "DEFAULT" {
		path = filepath.Join(os.Getenv("HOME"), ".config", "GoSleepy")
	}
	var mainPath = filepath.Join(path, "main.gsc")
	_, err := os.Stat(mainPath)
	
	errors.ReceiveError(err , "main.gsc dosent exist in path")
	return decode.DecodeFile(mainPath)
}