package main

import (
	"fmt"

	"github.com/abhinav-1504/golang/auth"
	"github.com/abhinav-1504/golang/user"
	"github.com/fatih/color"
)

func main() {
	auth.LoginWithCredentials("Abhinav", "123456")

	session := auth.GetSession()
	fmt.Println(session)

	user := user.User{
		Email: "abhinav@gmail.com",
		// Name:  "Abhinav",
	}

	//fmt.Println(user.Email, user.Name)

	color.Cyan(user.Email)
}

// To intialize module in go:
//go mod init github.com/abhinav-1504/golang

//  go: to add module requirements and sums:
//         go mod tidy

// go get github.com/fatih/color

// go mod tidy
