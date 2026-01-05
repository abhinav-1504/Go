package main

import "fmt"

type orderStatus string

const (
	Received  = "received"
	Confirmed = "confirmed"
	Packed    = "packed"
	Shipped   = "shipped"
	Delivered = "delivered"
)

func changeOrder(status orderStatus) {
	fmt.Println("Changing order status", status)
}

func main() {
	changeOrder(Delivered)
}
