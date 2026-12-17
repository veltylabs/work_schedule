//go:build wasm

package tests

import (
	"testing"

	"github.com/veltylabs/work_schedule/seed"
	"webtyp.com/layout/app/demotest"
)

// Cada caso de la demo abre y muestra sus pantallas en el navegador.
func TestDemo_EveryCaseOpens(t *testing.T) {
	demotest.EveryCase(t, seed.Demo)
}
