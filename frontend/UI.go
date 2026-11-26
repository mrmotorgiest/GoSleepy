package frontend
import(
	"strings"
	"strconv"
	"main/config/decode"
	"fyne.io/fyne/v2"
)

//currently try to make shit work before makin it good
// tiling is currently ignored due to not having floating and fixed not made yet
func (UIn *UIn) Setup(conf decode.DConfig) {
    parts := strings.Split(conf.Get("setup.resolution").(string), "x")

    UIn.main.width, _ = strconv.Atoi(parts[0])
    UIn.main.height, _ = strconv.Atoi(parts[1])

    UIn.main.window_mode = conf.Get("setup.window_mode").(string)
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

    window.ShowAndRun()
}

func NewUi() *UIn {
    return &UIn{}
}