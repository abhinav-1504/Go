package main

import (
	"fmt"
)

func main() {
	// i := 3
	// switch i {
	// case 1:
	// 	fmt.Println("Its one")
	// case 2:
	// 	fmt.Println("Its two")
	// case 3:
	// 	fmt.Println("Its three")
	// default:
	// 	fmt.Println("Other")
	// }

	// multiple conditons switch

	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("Its weekeend")
	// default:
	// 	fmt.Println("Normal day")
	// }

	//type switch
	whoAmI := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Print("Its Integer")
		case string:
			fmt.Println("Its String")
		case bool:
			fmt.Println("Its boolean")
		default:
			fmt.Println("Other")
		}
	}

	whoAmI(88.25)

}
