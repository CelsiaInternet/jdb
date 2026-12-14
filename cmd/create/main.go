package main

import (
	"github.com/celsiainternet/jdb/cmd/create/v2"
	"github.com/spf13/cobra"
)

/**
* main: Ejecuta el CLI de Cobra con el comando create.Create.
**/
func main() {
	var rootCmd = &cobra.Command{Use: "go"}
	rootCmd.AddCommand(create.Create)
	rootCmd.Execute()
}
