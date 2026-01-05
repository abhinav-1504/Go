package main

import "fmt"

// seding channel
// func processNum(numChan chan int) {
// 	for num := range numChan {
// 		fmt.Println("Processing the number", num)
// 		time.Sleep(time.Second * 2)
// 	}
// }

// receving
// func sum(result chan int, n1, n2 int) {
// 	ans := n1 + n2
// 	result <- ans

// }

// goroutine synchronizer
// func task(done chan bool) {
// 	defer func() { done <- true }()
// 	fmt.Println("Processing...")
// }

// func emailSender(emailChan chan string, done chan bool) {
// 	defer func() { done <- true }()
// 	for email := range emailChan {
// 		fmt.Println("Sending email to", email)
// 	}
// }

func emailSender(emailChan <-chan string, done chan<- bool) {
	defer func() { done <- true }()
	for email := range emailChan {
		fmt.Println("Sending email to", email)
	}
}

func main() {

	chan1 := make(chan int)
	chan2 := make(chan string)

	go func() {
		chan1 <- 1
	}()

	go func() {
		chan2 <- "Abhinav"
	}()

	for i := 0; i < 2; i++ {
		select {
		case chanVal1 := <-chan1:
			fmt.Println("Channel 1 is printing", chanVal1)
		case chanVal2 := <-chan2:
			fmt.Println("Channel 2 is printing", chanVal2)
		}
	}

	// emailChan := make(chan string)
	// done := make(chan bool)

	// go emailSender(emailChan, done)

	// for i := 0; i < 10; i++ {
	// 	emailChan <- fmt.Sprintf("%d@gmail.com", i)
	// }

	// fmt.Println("Done Sending")

	// this is important
	// close(emailChan)
	// <-done

	// done := make(chan bool)
	// go task(done)
	// <-done // blocking

	// result := make(chan int)
	// go sum(result, 5, 10)
	// res := <-result
	// fmt.Println(res)

	// numChan := make(chan int)
	// go processNum(numChan)
	// for {
	// 	numChan <- rand.Intn(100)
	// }
}
