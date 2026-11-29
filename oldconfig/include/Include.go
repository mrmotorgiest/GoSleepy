package include

import (
	"path/filepath"
	"strings"
)

type FileType uint8

const (
	UnknownFile FileType = iota
	ConfigFile
	PackageFile
	StyleFile
	CommentFile
)

func ClassifyFile(path string) FileType {
	name := strings.ToLower(filepath.Base(path))
	switch {
	case strings.HasSuffix(name, ".gsc.package"):
		return PackageFile
	case strings.HasSuffix(name, ".style"):
		return StyleFile
	case strings.HasSuffix(name, ".comment"):
		return CommentFile
	case strings.HasSuffix(name, ".gsc"):
		return ConfigFile
	default:
		return UnknownFile
	}
}

func ShouldSkipFile(path string) bool {
	switch ClassifyFile(path) {
	case ConfigFile, PackageFile:
		return false
	default:
		return true
	}
}
