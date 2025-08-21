package minitask

import "fmt"

type Bank struct {
	Name string
}
type Online struct {
	Name string
}
type Fiktif struct {
	Total []int
}

func (p *Bank) Payment(arr []int) {
	var total int
	for _, v := range arr {
		total += v
	}

	fmt.Printf("Pembayaran dengan nominal %d, telah sukses dari Bank %s\n", total, p.Name)
}

func (p *Online) Payment(arr []int) {
	var total int
	for _, v := range arr {
		total += v
	}

	fmt.Printf("Pembayaran dengan nominal %d, telah sukses dari %s\n", total, p.Name)
}

func (p *Fiktif) Payment(arr []int) {
	p.Total = append(p.Total, arr...)
}

func (p *Fiktif) PrintAllData() {
	fmt.Print("List Harga di Fiktif: ")
	for i, v := range p.Total {
		fmt.Printf("%d. %d\n", i+1, v)
	}
}

type MethodPayment interface {
	Payment(arr []int)
}

func UniversalPayment(priceList []int, methodPayment MethodPayment) {
	methodPayment.Payment(priceList)
}
