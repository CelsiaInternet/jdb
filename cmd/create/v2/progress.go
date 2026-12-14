package create

import (
	"fmt"
	"time"

	"github.com/schollz/progressbar/v3"
)

var bar *progressbar.ProgressBar

/**
* ProgressInit: Crea la barra de progreso global (100 pasos) si no existe y la devuelve.
* @return *progressbar.ProgressBar
**/
func ProgressInit() *progressbar.ProgressBar {
	fmt.Println("")

	if bar == nil {
		bar = progressbar.Default(100)
	}

	return bar
}

/**
* ProgressNext: Avanza step pasos la barra de progreso global (la crea si falta) y espera 40 ms.
* @param step int
* @return *progressbar.ProgressBar
**/
func ProgressNext(step int) *progressbar.ProgressBar {
	if bar == nil {
		bar = progressbar.Default(100)
	}
	bar.Add(step)
	time.Sleep(40 * time.Millisecond)

	return bar
}
