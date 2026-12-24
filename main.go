package main

import (
	"fmt"

	strategy "samples_of_patterns/Strategy"
)

var patternsRunFunc = map[int]func(){
	1: strategy.StrategyRun,
}

var patterns = []string{
	"Strategy",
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
