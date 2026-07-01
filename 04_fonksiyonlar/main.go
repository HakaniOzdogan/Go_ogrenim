package main

import "fmt"

func main() {
	// 1. Bolum: Basit fonksiyon cagrisi
	greet("Hakan")

	// 2. Bolum: Parametre alan ve deger donduren fonksiyon
	total := add(10, 20)
	fmt.Println("Toplam:", total)

	// 3. Bolum: Birden fazla deger donduren fonksiyon
	sum, difference := calculate(15, 5)
	fmt.Println("Toplam:", sum)
	fmt.Println("Fark:", difference)

	// 4. Bolum: Named return values
	area, perimeter := rectangleInfo(10, 4)
	fmt.Println("Alan:", area)
	fmt.Println("Cevre:", perimeter)

	// 5. Bolum: Anonymous function
	message := func(name string) string {
		return "Merhaba " + name
	}

	fmt.Println(message("Go"))

	// 6. Bolum: Defer
	defer fmt.Println("Bu satir main fonksiyonu biterken calisir")
	fmt.Println("Main fonksiyonu devam ediyor")
}

func greet(name string) {
	fmt.Println("Merhaba", name)
}

func add(a int, b int) int {
	return a + b
}

func calculate(a int, b int) (int, int) {
	return a + b, a - b
}

func rectangleInfo(width int, height int) (area int, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return
}
