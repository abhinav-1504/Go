package main

import "fmt"

func main() {

	// nums := []int{1, 2, 3, 4}
	// for i, num := range nums {
	// 	fmt.Println(num, i)
	// }

	// m := map[string]string{"name": "Abhinav", "middle_name": "Singh"}
	// for k, v := range m {
	// 	fmt.Println(k, v)
	// }

	for i, c := range "golang" {
		fmt.Println(i, string(c))
	}
}
