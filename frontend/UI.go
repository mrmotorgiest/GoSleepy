package frontend

import (
	"main/config"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
)

// currently try to make shit work before makin it good
// tiling is currently ignored due to not having floating and fixed not made yet
func (ui *UIn) Setup(conf config.Config) {
	ui.main.width = 1280
	ui.main.height = 720
	if resolution, ok := conf.Get("setup.resolution").(string); ok {
		width, height, found := strings.Cut(resolution, "x")
		if found {
			parsedWidth, widthErr := strconv.Atoi(width)
			parsedHeight, heightErr := strconv.Atoi(height)
			if widthErr == nil && heightErr == nil && parsedWidth > 0 && parsedHeight > 0 {
				ui.main.width = parsedWidth
				ui.main.height = parsedHeight
			}
		}
	}
	ui.main.window_mode = "windowed"
	if mode, ok := conf.Get("setup.window_mode").(string); ok && mode != "" {
		ui.main.window_mode = mode
	}
}

func (ui *UIn) Build(app fyne.App) {
	window := app.NewWindow("Application")

	switch ui.main.window_mode {
	case "fullscreen":
		window.SetFullScreen(true)

	case "windowed":
		window.SetFullScreen(false)
		window.Resize(fyne.NewSize(
			float32(ui.main.width),
			float32(ui.main.height),
		))

	default:
		window.SetFullScreen(false)
		window.Resize(fyne.NewSize(1280, 720))
	}

	window.Show()
}

func NewUi() *UIn {
	return &UIn{}
}
