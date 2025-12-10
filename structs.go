package main

import "fmt"

type messageToSendOne struct {
	phoneNumber int
	message     string
}

type user struct {
	name   string
	number int
}

type messageToSend struct {
	message   string
	sender    user
	recipient user
}

func canSendMessage(mToSend messageToSend) bool {


	if mToSend.sender.name == "" {
		return false
	}

	if mToSend.recipient.name == "" {
		return false
	}

	if mToSend.sender.number < 1 {
		return false
	}

	if mToSend.recipient.number < 1 {
		return false
	}

	return true
}

func main() {

	obj := messageToSend{
		message: "hello",
		sender: user{
			name:   "Poshan",
			number: 1234,
		},
		recipient: user{
			name:   "PoshanRecep",
			number: 3456,
		},
	}

	objTwo := messageToSend{
		message: "hello",
		sender: user{
			name:   "Poshan",
			number: 1234,
		},
		recipient: user{
			name:   "PoshanRecep",
		},
	}

	objOne := messageToSend{
		message: "hello",
		sender: user{
			name:   "",
			
		},
		recipient: user{
			name:   "PoshanRecep",
			number: 3456,
		},
	}

	condition := canSendMessage(obj)
	conditionOne := canSendMessage(objOne)
	conditionTwo := canSendMessage(objTwo)

	fmt.Println("Can send:", condition)
	fmt.Println("Can send:", conditionOne)

	fmt.Println("Can send:", conditionTwo)

	fmt.Println("Message:", obj)
}
