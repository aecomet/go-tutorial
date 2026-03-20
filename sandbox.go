package main

import (
	"fmt"
	"time"

	"go-tutorial/app"
)

func main() {
	fmt.Println("Welcome to the playground!")

	fmt.Println("The time is", time.Now())

	app.PackagesGo()
	app.ImportsGo()
	app.ExportsGo()
	app.FunctionsGo()
	app.FunctionContinuedGo()
	app.MultipleResultsGo()
	app.NameResultsGo()
	app.VariablesGo()
	app.VariablesWithInitializeGo()
	app.ShortVariableDeclarationsGo()
	app.ZeroValuesGo()
	app.TypeConversionsGo()
	app.TypeInterfaceGo()
	app.ConstantsGo()
	app.NumericConstantsGo()
}
