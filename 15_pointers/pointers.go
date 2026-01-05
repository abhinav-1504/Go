package main

import "fmt"

func changevalue(num *int) {
	*num++
	fmt.Println("Changed Value", *num)
}

func main() {
	num := 10
	changevalue(&num)
	fmt.Println("New Value", num)
}
