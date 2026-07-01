package main

import "fmt"

func main() {
	// 1. Bolum: Array
	numbers := [3]int{10, 20, 30}
	fmt.Println("Array:", numbers)
	fmt.Println("Array uzunlugu:", len(numbers))

	// 2. Bolum: Slice
	names := []string{"Hakan", "Arjeta", "Go"}
	fmt.Println("Slice:", names)

	names = append(names, "Backend")
	fmt.Println("Append sonrasi:", names)
	fmt.Println("Slice uzunlugu:", len(names))
	fmt.Println("Slice kapasitesi:", cap(names))

	// 3. Bolum: Range ile slice uzerinde gezme
	for index, name := range names {
		fmt.Println("Index:", index, "Deger:", name)
	}

	// 4. Bolum: Map
	ages := map[string]int{
		"Hakan": 25,
		"Go":    16,
	}

	fmt.Println("Map:", ages)
	fmt.Println("Hakan yas:", ages["Hakan"])

	ages["Arjeta"] = 22
	fmt.Println("Yeni map:", ages)

	delete(ages, "Go")
	fmt.Println("Silme sonrasi:", ages)

	// 5. Bolum: Map'te guvenli okuma
	age, exists := ages["Go"]
	if exists {
		fmt.Println("Go yas:", age)
	} else {
		fmt.Println("Go map icinde yok")
	}

	// 6. Bolum: Range ile map uzerinde gezme
	for name, age := range ages {
		fmt.Println("Kisi:", name, "Yas:", age)
	}
}
