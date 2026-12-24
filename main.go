package main

import (
	"fmt"

	factoryMethod "samples_of_patterns/Factory_Method"
	strategy "samples_of_patterns/Strategy"
)

var patternsRunFunc = map[int]func(){
	1: strategy.StrategyRun,
	2: factoryMethod.Run,
}

var patterns = []string{
	"Strategy",
	"Factory Method",
}

func main() {
	fmt.Println("Select pattern that you want to run:")

	for i, pattern := range patterns {
		fmt.Printf("%d. %s\n", i+1, pattern)
	}

	var choice int
	fmt.Print("Enter your choice: ")
	fmt.Scanln(&choice)

	if runFunc, exists := patternsRunFunc[choice]; exists {
		runFunc()
	} else {
		fmt.Println("Invalid choice")
	}
}
