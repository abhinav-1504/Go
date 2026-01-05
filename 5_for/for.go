package main

import "fmt"

// for -> only 1 way to loop
func main() {
	// while loop
	// i := 0
	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i++
	// }

	// infinte loop
	// i := 1
	// for {
	// 	fmt.Println(i + 1)
	// }

	// classic for loop
	// for i := 1; i <= 5; i++ {
	// 	if i == 2 {
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// range introduced in 1.22
	for i := range 10 {
		fmt.Println(i)
	}

}
