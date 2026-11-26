package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2/app"

	"main/config"
	"main/config/debug"
	"main/frontend"
)

func main() {
	loadStarted := time.Now()
	// splash start

	var a = app.New()
	var splash = frontend.ShowSplashScreen(a)
	var conf = config.FetchConfig("DEFAULT")

	debug.PrintConfig(conf)
	time.Sleep(time.Second)
	fmt.Println(conf.Get("setup.resolution"))

	splash.Close()

	// splash end
	elapsed := time.Since(loadStarted) 
	fmt.Printf("Config loaded in %s\n", elapsed)

	// main window

	var mainUI = frontend.NewUi()
	mainUI.Setup(conf)
	mainUI.Build(a)

	// main window end
	a.Run()
}
