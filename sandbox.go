package main

import (
	"fmt"
	"time"

	"go-tutorial/app"
	"go-tutorial/part2"
	"go-tutorial/part3"
	"go-tutorial/part4"
	"go-tutorial/part5"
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

	// Call the main function from part3 package
	part3.PointersGo()
	part3.StructsGo()
	part3.StructFieldsGo()
	part3.StructLiteralsGo()
	part3.StructPointersGo()
	part3.ArraysGo()
	part3.SlicesGo()
	part3.SliceLiteralsGo()
	part3.SliceBoundsGo()
	part3.SliceLenCapGo()
	part3.SlicesPointersGo()
	part3.NilSlicesGo()
	part3.MakingSlicesGo()
	part3.SlicesOfSliceGo()
	part3.AppendGo()
	part3.RangeGo()
	part3.RangeContinuedGo()
	part3.ExerciseSlicesGo()
	part3.MapsGo()
	part3.MapsLiteralGo()
	part3.MapsLiteralContinuedGo()
	part3.MutatingMapsGo()
	part3.ExerciseMapsGo()
	part3.FunctionValuesGo()
	part3.FunctionClosuresGo()
	part3.ExerciseFibonacciClosureGo()

	// Call the main function from part4 package
	part4.MethodsGo()
	part4.MethodsFuncsGo()
	part4.MethodsContinuedGo()
	part4.MethodsPointerGo()
	part4.MethodsPointersExplainedGo()
	part4.IndirectionGo()
	part4.IndirectionValuesGo()
	part4.MethodsWithPointerReceiversGo()
	part4.InterfacesGo()
	part4.InterfacesAreSatisfiedImplicitlyGo()
	part4.InterfaceValuesGo()
	part4.InterfaceValuesWithNilGo()
	part4.NilInterfaceValuesGo()
	part4.EmptyInterfaceGo()
	part4.TypeAssertionsGo()
	part4.TypeSwitchesGo()
	part4.StringerGo()
	part4.ExerciseStringerGo()
	part4.ErrorsGo()
	part4.ExerciseErrorsGo()
	part4.ReaderGo()
	part4.ExerciseReaderGo()
	part4.ExerciseRotReaderGo()
	part4.ImagesGo()
	part4.ExerciseImagesGo()

	// Call the main function from part5 package
	part5.GoroutinesGo()
	part5.ChannelsGo()
	part5.BufferedChannelsGo()
	part5.RangeAndCloseGo()
	part5.SelectGo()
	part5.DefaultSelectionGo()
	part5.ExerciseEquivalentBinaryTreesGo()
	part5.MutexCounterGo()
	part5.ExerciseWebCrawlerGo()
}
