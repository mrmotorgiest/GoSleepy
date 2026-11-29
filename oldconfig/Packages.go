package config

import "main/config/layout"

func NewConfig() Config {
	config := Config{
		Root:     layout.NewPackage(),
		Packages: make(map[string]layout.Package),
	}
	layout.SetPackageVariable(&config.Root, []string{"setup"}, "resolution", "1280x720")
	layout.SetPackageVariable(&config.Root, []string{"setup"}, "window_mode", "windowed")
	return config
}
