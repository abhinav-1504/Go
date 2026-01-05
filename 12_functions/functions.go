package main

// func add(a, b int) int {
// 	return a + b
// }

// func getLanguages() (string, string, bool) {
// 	return "GoLang", "Java", true
// }

func processIt(fn func(a int) int) {
	fn(2)
}

func main() {
	//result := add(9, 1)
	// lang1, lang2, _ := getLanguages()
	// fmt.Println(lang1, lang2)
	fn := func(a int) int {
		return 2
	}
	processIt(fn)
}
