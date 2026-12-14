package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/celsiainternet/jdb/agentsguide"
)

/**
* main: Prepara un proyecto que consume jdb: go mod tidy si ya hay codigo e instala la guia de agentes; sale con 1 si algo falla.
**/
func main() {
	if _, err := os.Stat("go.mod"); err != nil {
		fmt.Println("No se encontro go.mod en el directorio actual; ejecuta primero: go mod init <modulo> && go get github.com/celsiainternet/jdb/cmd/install")
		os.Exit(1)
	}

	ok := tidy()

	if err := agentsguide.Install(); err != nil {
		fmt.Printf("Advertencia: no se pudo instalar la guia de agentes - %v\n", err)
		ok = false
	} else {
		fmt.Println("Guia de agentes de jdb instalada en .claude/guides/jdb/ (referenciada desde CLAUDE.md y AGENTS.md)")
	}

	if _, err := os.Stat(".claude/guides/elvis"); err != nil {
		fmt.Println("jdb usa elvis: instala tambien su guia con go run github.com/celsiainternet/elvis/cmd/install")
	}

	if !ok {
		os.Exit(1)
	}
}

/**
* tidy: Ejecuta go mod tidy solo si el modulo ya tiene paquetes Go (en un proyecto vacio quitaria jdb del go.mod).
* @return bool
**/
func tidy() bool {
	if !hasPackages() {
		fmt.Println("El proyecto aun no tiene codigo: se omite go mod tidy")
		return true
	}

	fmt.Println("Ejecutando go mod tidy...")
	out, err := exec.Command("go", "mod", "tidy").CombinedOutput()
	if err != nil {
		fmt.Printf("go mod tidy fallo: %v\n%s\n", err, out)
		return false
	}

	fmt.Println("go.mod actualizado")
	return true
}

/**
* hasPackages: Indica si el modulo actual tiene al menos un paquete Go.
* @return bool
**/
func hasPackages() bool {
	out, err := exec.Command("go", "list", "-e", "-f", "{{if .GoFiles}}{{.ImportPath}}{{end}}", "./...").Output()
	if err != nil {
		return false
	}

	return strings.TrimSpace(string(out)) != ""
}
