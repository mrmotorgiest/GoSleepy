package main
import (
	"fmt"

	"fyne.io/fyne/v2/app"
	"main/config"
	"main/config/debug"
)

func main() {
	a := app.New()
	config := config.FetchConfig("DEFAULT")
	debug.PrintConfig(config)

	fmt.Println(config.Get("something.boolean"))
	a.Run()
}
