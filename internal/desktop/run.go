package desktop

import (
	"context"
	"embed"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	window "github.com/wailsapp/wails/v2/pkg/runtime"

	"localops/internal/core"
)

//go:embed assets
var assets embed.FS

//go:embed icon.png
var icon []byte

func Run() error {
	b := open(context.Background(), core.Root(), os.Getenv("LOCALOPS_USER"))
	defer b.close()
	settings := &options.App{
		Title: "LocalOps", Width: 1280, Height: 860, MinWidth: 960, MinHeight: 640,
		BackgroundColour: options.NewRGB(231, 242, 252),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup: func(ctx context.Context) {
			b.progress = func(line string) { window.EventsEmit(ctx, "install", line) }
		},
		Linux: &linux.Options{Icon: icon, ProgramName: "LocalOps", WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand},
		Bind:  []any{b},
	}
	if b.Theme() == "dark" {
		settings.BackgroundColour = options.NewRGB(13, 23, 31)
	}
	if runtime.GOOS == "darwin" {
		settings.Menu = menu.NewMenuFromItems(menu.AppMenu(), menu.EditMenu())
	}
	return wails.Run(settings)
}
