package main

import "fmt"

func main() {
	// creating map
	// m := make(map[string]string)
	// // setting an element
	// m["name"] = "Abhinav"
	// m["area"] = "backend"
	// // getting an element
	// fmt.Println(m["name"], m["area"])
	// IMP: if key does not exists in the map then it returns zero value

	// m := make(map[string]int)
	// m["age"] = 23
	// m["phone"] = 123456789
	// fmt.Println(m["age"], m["phone"])
	// fmt.Println(len(m))

	// delete(m, "phone")

	// fmt.Println(m["age"], m["phone"])
	// fmt.Println(len(m))
	// clear(m)
	// fmt.Println(m["age"])

	// fmt.Println(m)
	m := map[string]int{"phone": 258795, "age": 23}

	v, ok := m["phones"]
	fmt.Println(v)
	if ok {
		fmt.Println("ALL OK")
	} else {
		fmt.Println("NOT OK")
	}

}
