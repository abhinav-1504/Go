package main

import (
	"fmt"
	"time"
)

type customer struct {
	name  string
	phone string
}

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time
	customer
}

// setting intial values like constructor
func newOrder(id string, amount float32, status string) *order {
	myorder := order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &myorder
}

func (o *order) changeStatus(status string) {
	o.status = status
}

func main() {
	// newCustomer := customer{
	// 	name:  "Abhinav",
	// 	phone: "123456789",
	// }

	myorder := order{
		id:     "1",
		amount: 50.36,
		status: "PACKED",
		customer: customer{
			name:  "Abhinav",
			phone: "123456789",
		},
	}
	fmt.Println(myorder)
	fmt.Println(myorder.customer.name)

	// myorder := newOrder("1", 100, "Shipped")
	// fmt.Println(myorder)

	// language := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}

	// fmt.Println(language)

	// if we don't set any field, default value is zero value
	// int => 0, float => 0, string "", bool => false
	// fmt.Println(myorder)
	// myorder.changeStatus("SHIPPED")
	// fmt.Println(myorder)
	// myorder.createdAt = time.Now()
	// fmt.Println(myorder)

}
