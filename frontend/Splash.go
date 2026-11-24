package frontend

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// still an placeholder
func ShowSplashScreen(app fyne.App) fyne.Window {
	splash := app.NewWindow("GoSleepy Splash")
	splash.Resize(fyne.NewSize(400, 400))

	title := widget.NewLabel("GoSleepy")
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{Bold: true}

	subtitle := widget.NewLabel("In development")
	subtitle.Alignment = fyne.TextAlignCenter

	content := container.NewPadded(
		container.NewVBox(title, subtitle),
	)
	splash.SetContent(content)
	splash.CenterOnScreen()

	splash.Show()
	return splash
}
