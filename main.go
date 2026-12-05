package main

import (
	"main/config"

	"fyne.io/fyne/v2/app"
)

func main() {
	var a = app.New()

	config := config.Config{}
	config.Load(".")

	a.Run()
}
