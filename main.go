package main

import (
	"strconv"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Avisos")

	fechaElegida, f := FechaWidget()

	diaBind := binding.NewString()

	d := strconv.Itoa(f.Dia)
	diaBind.Set(d)
	l := widget.NewLabelWithData(diaBind)

	mainContainer := container.New(
		layout.NewCustomPaddedVBoxLayout(12),
		fechaElegida,
		l,
	)

	appContainer := container.New(
		layout.CustomPaddedLayout{TopPadding: 12, RightPadding: 12, BottomPadding: 12, LeftPadding: 12},
		mainContainer,
	)

	w.SetContent(appContainer)
	w.ShowAndRun()
}
