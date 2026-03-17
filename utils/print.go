package utils

import "fmt"

func PrintSlice[T any](items []T) {
	for i, item := range items {
		fmt.Printf("%v", item)
		if i != len(items)-1 {
			fmt.Printf(", ")
		}
	}
	fmt.Println()
}
