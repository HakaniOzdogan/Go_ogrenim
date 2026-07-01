package main

import "fmt"

func main() {
	name := "Hakan"
	age := 25

	fmt.Println("Merhaba", name)
	fmt.Println("Yas:", age)

	if isAdult(age) {
		fmt.Println("Durum: yetiskin")
	} else {
		fmt.Println("Durum: yetiskin degil")
	}

	sum, difference := calculate(10, 4)
	fmt.Println("Toplam:", sum)
	fmt.Println("Fark:", difference)

	for i := 1; i <= 5; i++ {
		fmt.Println("Dongu:", i)
	}
}

func isAdult(age int) bool {
	return age >= 18
}

func calculate(a int, b int) (int, int) {
	return a + b, a - b
}
