package main

import "fmt"

const surname = "Chauhan"

func main() {
	const name = "Abhinav"
	//	name = Singh
	fmt.Println(name)
	fmt.Println(surname)

	const (
		port = 5000
		host = "localhost"
	)
	fmt.Println(port, host)
}
