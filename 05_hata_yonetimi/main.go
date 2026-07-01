package main

import (
	"errors"
	"fmt"
)

func main() {
	// 1. Bolum: Hata donduren fonksiyon
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Hata:", err)
		return
	}

	fmt.Println("Bolme sonucu:", result)

	// 2. Bolum: Hatayi yakalama
	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Hata yakalandi:", err)
	}

	// 3. Bolum: Validasyon hatasi
	username := "go"
	if err := validateUsername(username); err != nil {
		fmt.Println("Kullanici adi hatasi:", err)
	}

	// 4. Bolum: Hatayi sarmalama
	if err := createUser(username); err != nil {
		fmt.Println("Kullanici olusturulamadi:", err)
	}
}

func divide(a int, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("sifira bolme yapilamaz")
	}

	return a / b, nil
}

func validateUsername(username string) error {
	if username == "" {
		return errors.New("kullanici adi bos olamaz")
	}

	if len(username) < 3 {
		return fmt.Errorf("kullanici adi cok kisa: %s", username)
	}

	return nil
}

func createUser(username string) error {
	if err := validateUsername(username); err != nil {
		return fmt.Errorf("createUser validasyon hatasi: %w", err)
	}

	fmt.Println("Kullanici olusturuldu:", username)
	return nil
}
