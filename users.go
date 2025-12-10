
package main

import "fmt"

type User struct {
	Name string
	Membership
}

type Membership struct {
	Type             string
	MessageCharLimit int
}

func newUser(name string, membershipType string) User {
	membership := Membership{Type: membershipType}
	if membershipType == "premium" {
		membership.MessageCharLimit = 1000
	} else {
		membership.Type = "standard"
		membership.MessageCharLimit = 100
	}
	return User{Name: name, Membership: membership}
}

func main() {

	user := User {
		Name : "Poshan", 
		Membership: Membership{
			Type: "standard",
			MessageCharLimit: 4,
		},
	}

	new := newUser("hello", "premium")

	fmt.Println(new, user)

}