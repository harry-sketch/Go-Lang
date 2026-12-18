package main

import (
	"github.com/fatih/color"
	"github.com/harry-sketch/test/11/auth"
	"github.com/harry-sketch/test/11/user"
)

func main() {

	auth.LoginWithCreds("Harsh", "harsh@test.com")

	session := auth.UserSession()

	user := user.TUser{
		Name:  "Harsh",
		Age:   31,
		Email: "harsh@test.com",
	}

	color.Red(user.Email)

	color.Green(session)

}
