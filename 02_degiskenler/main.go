package main

import "fmt"

func main() {
	name := "Hakan"
	age := 25
	height := 1.78
	isLearningGo := true

	fmt.Println("Isim:", name)
	fmt.Println("Yas:", age)
	fmt.Println("Boy:", height)
	fmt.Println("Go ogreniyor mu?", isLearningGo)

	var city string
	var score int
	var average float64
	var isActive bool

	fmt.Println("Bos string:", city)
	fmt.Println("Bos int:", score)
	fmt.Println("Bos float64:", average)
	fmt.Println("Bos bool:", isActive)

	const language = "Go"
	const passingGrade = 60

	fmt.Println("Dil:", language)
	fmt.Println("Gecme notu:", passingGrade)

	a := 10
	b := 3

	fmt.Println("Tam sayi bolme:", a/b)
	fmt.Println("Ondalik bolme:", float64(a)/float64(b))
}
