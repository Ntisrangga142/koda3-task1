package main

import (
	"fmt"
	"mintask-go-2/minitask"
)

func main() {
	// Nomor 1
	data, err := minitask.FileReader("./minitask")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(data)
	}
	data1, err1 := minitask.FileReader("./file.txt")
	if err1 != nil {
		fmt.Println(err1)
	} else {
		fmt.Println(data1)
	}

	// Nomor 2
	fmt.Printf("Nomor 2\n")
	user := minitask.NewPerson("Tono", "Jl Merdeka", "081289085676")
	user.PrintData()
	fmt.Println()
	user.GreetPerson()
	user.SetterPerson("Andi")
	user.GreetPerson()

	// Nomor 3
	bri := minitask.Bank{Name: "BRI"}
	bca := minitask.Bank{Name: "BCA"}
	mandiri := minitask.Bank{Name: "Mandiri"}

	ovo := minitask.Online{Name: "OVO"}
	gopay := minitask.Online{Name: "Go-Pay"}

	fiktif := minitask.Fiktif{}

	minitask.UniversalPayment([]int{15000, 25000, 35000, 45000, 55000}, &bri)
	minitask.UniversalPayment([]int{15000, 25000, 35000, 45000, 55000}, &bca)
	minitask.UniversalPayment([]int{15000, 25000, 35000, 45000, 55000}, &mandiri)

	minitask.UniversalPayment([]int{15000, 25000, 35000, 45000, 55000}, &ovo)
	minitask.UniversalPayment([]int{15000, 25000, 35000, 45000, 55000}, &gopay)

	minitask.UniversalPayment([]int{15000, 25000, 35000, 45000, 55000}, &fiktif)

	fiktif.PrintAllData()
}
