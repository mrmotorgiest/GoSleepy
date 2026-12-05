package config

import "main/config/parse"

// Loads the config from path,
// Always looks for main.gsc and loads it first. Always prints out debug info.
func (Config Config) Load(path string) {
	path = parse.ParsePath(path)
}
