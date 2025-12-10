package main


type expense interface {
	cost() float64
}

type email struct {
	isSubscribed bool
	body         string
	toAddress    string
}

type sms struct {
	isSubscribed  bool
	body          string
	toPhoneNumber string
}

type invalid struct{}

func (e email) cost() float64 {
	if !e.isSubscribed {
		return float64(len(e.body)) * .05
	}
	return float64(len(e.body)) * .01
}

func (s sms) cost() float64 {
	if !s.isSubscribed {
		return float64(len(s.body)) * .1
	}
	return float64(len(s.body)) * .03
}

func (i invalid) cost() float64 {
	return 0.0
}

func printNumericValue(num interface{}) {
	switch v := num.(type) {
	case int:
		fmt.Printf("%T\n", v)
	case string:
		fmt.Printf("%T\n", v)
	default:
		fmt.Printf("%T\n", v)
	}

}

func getExpenseReport(e expense) (string, float64) {

// A type switch is similar to a regular switch statement, but the cases specify types instead of values.

	switch v := e.(type) {

	case email:
		return "Email", v.cost()

	case sms:
		return "SMS", v.cost()

	case invalid:
		return "Invalid Expense", v.cost()

	default:
		return "Unknown", 0.0
	}
}

func main() {
	e := email{
		isSubscribed: false,
		body:         "Hello world email",
		toAddress:    "test@example.com",
	}

	s := sms{
		isSubscribed:  true,
		body:          "Test SMS",
		toPhoneNumber: "1234567890",
	}

	i := invalid{}

	println(getExpenseReport(e))
	println(getExpenseReport(s))
	println(getExpenseReport(i))
}

