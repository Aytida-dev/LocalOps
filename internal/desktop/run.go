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

const wide, tall, taskbar = 1280, 860, 64

func fit(width, height int) (int, int) {
	return min(wide, width), min(tall, height-taskbar)
}

func shrink(ctx context.Context) {
	screens, err := window.ScreenGetAll(ctx)
	if err != nil {
		return
	}
	for _, s := range screens {
		if width, height := fit(s.Size.Width, s.Size.Height); s.IsCurrent && (width < wide || height < tall) {
			window.WindowSetSize(ctx, width, height)
			window.WindowCenter(ctx)
		}
	}
}

func Run() error {
	b := open(context.Background(), core.Root(), os.Getenv("LOCALOPS_USER"))
	defer b.close()
	settings := &options.App{
		Title: "LocalOps", Width: wide, Height: tall, MinWidth: 420, MinHeight: 360,
		BackgroundColour: options.NewRGB(231, 242, 252),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup: func(ctx context.Context) {
			b.progress = func(line string) { window.EventsEmit(ctx, "install", line) }
			b.report = func(n int) { window.EventsEmit(ctx, "update", n) }
			b.quit = func() { window.Quit(ctx) }
			if runtime.GOOS == "windows" {
				shrink(ctx)
			}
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
