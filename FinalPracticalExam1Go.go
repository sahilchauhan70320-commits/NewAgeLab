package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 { return b.Price * float64(b.Copies) }

// Pointer receiver is needed as a value receiver would modify only a copy and the caller's Price would'nt change.
func (b *Book) ApplyDiscount(percent float64) { b.Price -= b.Price * percent / 100 }

func main() {
	b1 := Book{"novel", 500, 4}
	b2 := Book{"manga", 350, 3}
	fmt.Println(b1.TotalValue(), b2.TotalValue())
	b1.ApplyDiscount(10)

}
//OutPut:2000 1050
//450 1800
