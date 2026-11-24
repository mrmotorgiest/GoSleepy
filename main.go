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
	var a = app.New()
	var splash = frontend.ShowSplashScreen(a)
	
	loadStarted := time.Now()

	var conf = config.FetchConfig("DEFAULT")
	debug.PrintConfig(conf)
	//time.Sleep(time.Second)

	elapsed := time.Since(loadStarted)
	fmt.Printf("Config loaded in %s\n", elapsed)

	fmt.Println(conf.Get("something.boolean"))
	
	splash.Close()
	a.Run()
}
