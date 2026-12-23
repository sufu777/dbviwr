package main

import (
	"dbviwr/ui/pages"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.Theme.SetSource(mygo.ThemeLight)
	workSpace := pages.NewWorkSpace()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "dbviwr",
			Width:     1300,
			Height:    750,
			MinWidth:  320,
			MinHeight: 280,
			// Opens where the user left it last time.
			//StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(workSpace.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
