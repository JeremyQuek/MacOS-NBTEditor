package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/src
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

const appName = "NBTEditor"

func main() {
	app := NewApp()

	emit := func(name string) func(*menu.CallbackData) {
		return func(*menu.CallbackData) { runtime.EventsEmit(app.ctx, "menu", name) }
	}
	appMenu := menu.NewMenu()
	appMenu.Append(menu.AppMenu())
	file := appMenu.AddSubmenu("File")
	file.AddText("Open Folder…", keys.CmdOrCtrl("o"), emit("open-folder"))
	file.AddText("Open File…", keys.Combo("o", keys.CmdOrCtrlKey, keys.ShiftKey), emit("open-file"))
	file.AddSeparator()
	file.AddText("Save", keys.CmdOrCtrl("s"), emit("save"))
	file.AddSeparator()
	file.AddText("Show Backups in Finder", nil, func(*menu.CallbackData) { app.RevealBackups() })
	appMenu.Append(menu.EditMenu()) // the system menu; makes ⌘C/⌘V work in text fields
	view := appMenu.AddSubmenu("View")
	view.AddText("Find", keys.CmdOrCtrl("f"), emit("find"))
	appMenu.Append(menu.WindowMenu())

	err := wails.Run(&options.App{
		Title:     appName,
		Width:     1120,
		Height:    760,
		MinWidth:  760,
		MinHeight: 480,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Menu:             appMenu,
		BackgroundColour: options.NewRGBA(250, 250, 249, 255),
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		Mac: &mac.Options{
			TitleBar:   mac.TitleBarHiddenInset(),
			Appearance: mac.DefaultAppearance,
			About: &mac.AboutInfo{
				Title:   appName,
				Message: "Browse Minecraft Java saves and edit .dat files.",
				Icon:    icon,
			},
		},
		Bind: []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
