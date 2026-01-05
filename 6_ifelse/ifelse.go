package main

import "fmt"

func main() {
	// age := 15
	// if age >= 18 {
	// 	fmt.Println("Person is an adult")
	// } else {
	// 	fmt.Println("Person is not an adult")
	// }

	// age := 15
	// if age >= 18 && age <= 60 {
	// 	fmt.Println("Person is an adult")
	// } else if age >= 60 {
	// 	fmt.Println("Person is senior citizen")
	// } else {
	// 	fmt.Println("Person is teenager")
	// }

	// var role = "admin"
	// var hasPermission = true
	// if role == "admin" && hasPermission {
	// 	fmt.Println("ADMIN LOGIN !!")
	// }

	// we can declare variable inside if
	if age := 62; age >= 18 && age <= 60 {
		fmt.Println("Person is an adult")
	} else if age > 60 {
		fmt.Println("Person is senior citizen")
	}

	// go does not have ternary operator , we will have to use normal if-else
}
