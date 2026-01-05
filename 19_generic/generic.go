package main

import "fmt"

func printSlice[T comparable, V string](items []T, names V) {
	for _, item := range items {
		fmt.Println(item, names)
	}
}

// func printSlice[T string | int | bool](items []T) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

// func printSlice[T any](items []T) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

func main() {
	name := []string{"Abhinav", "Singh", "Chauhan"}
	nums := []int{1, 3, 4, 5, 6, 7, 788, 8}
	bool := []bool{true, false, true}
	names := "Golang"
	printSlice(name, names)
	printSlice(nums, names)
	printSlice(bool, names)
}
