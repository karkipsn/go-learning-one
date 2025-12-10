package main

import "fmt"

// Interface
type notification interface {
	importance() int
}

// --------------------
// Struct Definitions
// --------------------

type directMessage struct {
	senderUsername string
	messageContent string
	priorityLevel  int
	isUrgent       bool
}

func (dm directMessage) importance() int {
	if dm.isUrgent {
		return 50
	}
	return dm.priorityLevel
}

type groupMessage struct {
	groupName      string
	messageContent string
	priorityLevel  int
}

func (gm groupMessage) importance() int {
	return gm.priorityLevel
}

type systemAlert struct {
	alertCode      string
	messageContent string
}

func (sa systemAlert) importance() int {
	return 100
}

// --------------------
// processNotification
// --------------------

func processNotification(n notification) (string, int) {

	// Use type switch in the Go Lang.
	switch v := n.(type) {

	case directMessage:
		return v.senderUsername, v.importance()

	case groupMessage:
		return v.groupName, v.importance()

	case systemAlert:
		return v.alertCode, v.importance()

	default:
		return "", 0
	}
}

// --------------------
// Main Function
// --------------------

func main() {

	dm := directMessage{
		senderUsername: "poshan123",
		messageContent: "Urgent message!",
		priorityLevel:  5,
		isUrgent:       true,
	}

	gm := groupMessage{
		groupName:      "Developers",
		messageContent: "Standup meeting at 10.",
		priorityLevel:  20,
	}

	sa := systemAlert{
		alertCode:      "SYS-500",
		messageContent: "Internal server issue.",
	}

	// Call processNotification
	fmt.Println(processNotification(dm)) // poshan123 50
	fmt.Println(processNotification(gm)) // Developers 20
	fmt.Println(processNotification(sa)) // SYS-500 100
}
