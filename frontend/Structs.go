package frontend
import (
)

// Im trying to make the UI more centered around an 1 struct
// and everything else is an method / type under it
type UIn struct {
	main Setup
}

// setup are thing required to run
type Setup struct {
	width int
	height int

	tiling string
	window_mode string
}