package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type FechaElegida struct {
	Dia       int
	MesTime   time.Month
	MesNombre string
	Año       int
}

var mesesSpain = []string{
	"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
	"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
}

func arrayNumerosACadenas(min, max int) []string {
	var valores []string
	for x := min; x <= max; x++ {
		valores = append(valores, strconv.Itoa(x))
	}
	return valores
}

func maxDiasMes(año, mes int) int {
	var maxdias int
	switch mes {
	case 0, 2, 4, 6, 7, 9, 11:
		maxdias = 31
	case 3, 5, 8, 10:
		maxdias = 30
	case 1:
		if año%400 == 0 {
			maxdias = 29
			break
		}
		if año%4 == 0 && año%100 != 0 {
			maxdias = 29
			break
		}
		if año%4 != 0 || año%100 == 0 {
			maxdias = 28
			break
		}
	}
	return maxdias
}

func FechaWidget() (*fyne.Container, *FechaElegida) {
	año, mes, dia := time.Now().Date()
	mesNombre := mesesSpain[int(mes)-1]

	fecha := FechaElegida{
		Dia:       dia,
		MesTime:   mes,
		MesNombre: mesNombre,
		Año:       año,
	}

	var maxDias int = maxDiasMes(año, int(mes)-1)
	var opcionesDia []string = arrayNumerosACadenas(dia, maxDias)
	DiaSelect := widget.NewSelect(
		opcionesDia,
		func(s string) {
		},
	)
	DiaSelect.PlaceHolder = strconv.Itoa(dia)
	DiaSelect.OnChanged = func(s string) { fecha.Dia, _ = strconv.Atoi(s) }

	MesSelect := widget.NewSelect(
		mesesSpain,
		func(s string) {
		},
	)
	MesSelect.PlaceHolder = mesesSpain[int(mes)-1]
	MesSelect.OnChanged = func(s string) {
		DiaSelect.ClearSelected()
		DiaSelect.PlaceHolder = "Día"
		DiaSelect.Refresh()
		maxDias = maxDiasMes(año, slices.Index(mesesSpain, s))
		opcionesDia = arrayNumerosACadenas(1, maxDias)
		DiaSelect.Options = opcionesDia
		fecha.MesTime = time.Month(MesSelect.SelectedIndex() + 1)
		fecha.MesNombre = MesSelect.Selected
	}

	var añosOpciones []string
	for i := año; i <= año+3; i++ {
		añosOpciones = append(añosOpciones, strconv.Itoa(i))
	}
	AñoSelect := widget.NewSelect(
		añosOpciones,
		func(s string) {
		},
	)
	AñoSelect.PlaceHolder = strconv.Itoa(año)
	AñoSelect.OnChanged = func(s string) {
		fecha.Año, _ = strconv.Atoi(s)
		MesSelect.ClearSelected()
		MesSelect.PlaceHolder = "Mes"
		MesSelect.Refresh()
		DiaSelect.ClearSelected()
		DiaSelect.PlaceHolder = "Día"
		DiaSelect.Refresh()
	}

	BotonAceptarFecha := widget.NewButton(
		"Aceptar",
		func() {
			if fecha.MesTime != 0 && fecha.Dia != 0 {
				fmt.Println(fecha)
			}
		},
	)

	FechaContainer := container.New(
		layout.NewCustomPaddedHBoxLayout(10),
		AñoSelect,
		MesSelect,
		DiaSelect,
		BotonAceptarFecha,
	)

	return FechaContainer, &fecha
}
