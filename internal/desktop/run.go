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

func Run() error {
	b := open(context.Background(), core.Root(), os.Getenv("LOCALOPS_USER"))
	defer b.close()
	settings := &options.App{
		Title: "LocalOps", Width: 1240, Height: 820, MinWidth: 900, MinHeight: 600,
		BackgroundColour: options.NewRGB(255, 255, 255),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup: func(ctx context.Context) {
			b.progress = func(line string) { window.EventsEmit(ctx, "install", line) }
		},
		Linux: &linux.Options{ProgramName: "LocalOps", WebviewGpuPolicy: linux.WebviewGpuPolicyNever},
		Bind:  []any{b},
	}
	if runtime.GOOS == "darwin" {
		settings.Menu = menu.NewMenuFromItems(menu.AppMenu(), menu.EditMenu())
	}
	return wails.Run(settings)
}
