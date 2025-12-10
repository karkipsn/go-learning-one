package main

type employee interface {
	getName() string
	getSalary() int
}

type contractor struct {
	name         string
	hourlyPay    int
	hoursPerYear int
}

func (c contractor) getName() string {
	return c.name
}

func (c contractor) getSalary() int {
	return c.hourlyPay * c.hoursPerYear
}

type fullTime struct {
	name   string
	salary int
}

func (ft fullTime) getSalary() int {
	return ft.salary
}

func (ft fullTime) getName() string {
	return ft.name
}

func main() {
	c := contractor{name: "Sam", hourlyPay: 50, hoursPerYear: 2000}
	f := fullTime{name: "Alex", salary: 90000}

	employees := []employee{c, f}

	for _, e := range employees {
		println(e.getName(), "earns", e.getSalary())
	}
}

