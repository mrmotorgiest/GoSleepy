package flist

// FList is an array raw files that are sorted and loaded
// they are sotred by commands > default > style > plugins
type FList struct {
	Files []RawFile
}

// an raw file
type RawFile struct {
	Path   string
	Type   string
	Source string
}
