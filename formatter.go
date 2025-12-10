package main

// Implement the formatter interface
type formatter interface {
	format() string
}

// plainText struct
type plainText struct {
	message string
}

//  confirms the interface formatter by the plaintext struct
func (p plainText) format() string {
	return p.message
}

// bold struct
type bold struct {
	message string
}

//  confirms the interface formatter by the bold struct
func (b bold) format() string {
	return "**" + b.message + "**"
}

// code struct
type code struct {
	message string
}

//  confirms the interface formatter by the code struct
func (c code) format() string {
	return "`" + c.message + "`"
}

//  sendMessage will pass the interface and can work for all the srtructs satisfying the interface named formatter.
func sendMessage(format formatter) string {
	return format.format()
}

func main() {
	msg1 := plainText{message: "Hello"}
	msg2 := bold{message: "Hello"}
	msg3 := code{message: "Hello"}

	println(sendMessage(msg1)) // Hello
	println(sendMessage(msg2)) // **Hello**
	println(sendMessage(msg3)) // `Hello`
}
