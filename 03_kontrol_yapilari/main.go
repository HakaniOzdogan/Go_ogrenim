package main

import "fmt"

func main() {
	age := 25

	if age >= 18 {
		fmt.Println("Yetiskin")
	} else {
		fmt.Println("Yetiskin degil")
	}

	score := 82

	if score >= 90 {
		fmt.Println("Harf notu: AA")
	} else if score >= 80 {
		fmt.Println("Harf notu: BA")
	} else if score >= 70 {
		fmt.Println("Harf notu: BB")
	} else {
		fmt.Println("Harf notu: FF")
	}

	day := "carsamba"

	switch day {
	case "pazartesi":
		fmt.Println("Haftanin baslangici")
	case "carsamba":
		fmt.Println("Haftanin ortasi")
	case "cumartesi", "pazar":
		fmt.Println("Hafta sonu")
	default:
		fmt.Println("Normal gun")
	}

	for i := 1; i <= 5; i++ {
		fmt.Println("Sayac:", i)
	}

	number := 1
	for number <= 3 {
		fmt.Println("While gibi for:", number)
		number++
	}

	for {
		fmt.Println("Sonsuz dongu, break ile cikiyoruz")
		break
	}

	for i := 1; i <= 10; i++ {
		if i%2 != 0 {
			continue
		}

		fmt.Println("Cift sayi:", i)
	}
}
