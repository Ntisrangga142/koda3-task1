package minitask

import "fmt"

type Person struct {
	Name    string
	Address string
	Phone   string
}

func NewPerson(name, address, phone string) Person {
	return Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (x *Person) PrintData() {
	fmt.Printf("Biodata\n")
	fmt.Printf("Name    : %s\n", x.Name)
	fmt.Printf("Address : %s\n", x.Address)
	fmt.Printf("Phone   : %s\n", x.Phone)
}

func (x *Person) GreetPerson() {
	fmt.Printf("Welcome %s\n", x.Name)
}

func (x *Person) SetterPerson(newName string) {
	x.Name = newName
}
