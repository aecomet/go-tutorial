package main

import (
	"fmt"
	"time"

	"go-tutorial/app"
	"go-tutorial/part2"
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

	// Call the main function from part2 package
	part2.ForLoopGo()
	part2.ForLoopContinuedGo()
	part2.ForLoopIsGosWhileGo()
	part2.ForeverGo()
	part2.IfGo()
	part2.IfAndElseGo()
	part2.IfWithAShortStatementGo()
	part2.ExerciseLoopsAndFunctionsGo()
	part2.SwitchGo()
	part2.SwitchEvaluationOrderGo()
	part2.SwitchWithNoConditionGo()
	part2.DeferGo()
	part2.DeferMultipleGo()
}
