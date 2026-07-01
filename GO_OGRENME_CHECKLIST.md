# Go Ogrenme Template

Bu dosya Go ogrenme surecini adim adim takip etmek icin hazirlandi.
Her konu bittiginde checkbox'i isaretle, kisa notlarini ekle ve mutlaka kucuk bir pratik yap.

## Genel Hedef

- [ ] Go dilinin temel syntax'ini ogrenmek
- [ ] Konsol uygulamalari yazabilmek
- [ ] Fonksiyon, struct, slice, map ve interface mantigini anlamak
- [ ] Hata yonetimini Go tarzinda kullanmak
- [ ] Basit HTTP API yazabilmek
- [ ] Test yazmayi ogrenmek
- [ ] Kucuk bir bitirme projesi tamamlamak

## Calisma Kurali

Her konu icin sirayla sunlari yap:

1. Konuyu oku/anla
2. Kucuk ornegi yaz
3. Kendi ornegini yaz
4. Hata alirsan hatayi not et
5. Konuyu tamamlayinca checkbox'i isaretle

## 1. Hafta - Go'ya Giris

- [ ] Go nedir, nerelerde kullanilir?
- [ ] Go kurulumu kontrolu: `go version`
- [ ] Ilk dosya: `main.go`
- [ ] `package main` ne demek?
- [ ] `func main()` ne demek?
- [ ] `import` mantigi
- [ ] `fmt.Println()` ile ekrana yazi yazdirma
- [ ] `go run main.go` ile program calistirma

### Pratik

- [ ] Adimi ekrana yazdiran program
- [ ] Ad, yas ve hedefimi yazdiran program
- [ ] Birden fazla `fmt.Println()` kullanan program

### Notlar

```txt
Buraya 1. hafta notlarini yaz.
```

## 2. Hafta - Degiskenler ve Temel Tipler

- [ ] `var` ile degisken tanimlama
- [ ] `:=` ile kisa degisken tanimlama
- [ ] `string`
- [ ] `int`
- [ ] `float64`
- [ ] `bool`
- [ ] Sabitler: `const`
- [ ] Tip donusumleri

### Pratik

- [ ] Isim, yas, boy ve ogrenci bilgilerini degiskenlerde tut
- [ ] Iki sayiyi topla ve sonucu yazdir
- [ ] Celsius/Fahrenheit donusumu yapan program yaz

### Notlar

```txt
Buraya 2. hafta notlarini yaz.
```

## 3. Hafta - Kontrol Yapilari

- [ ] `if`
- [ ] `else`
- [ ] `else if`
- [ ] Karsilastirma operatorleri
- [ ] Mantiksal operatorler: `&&`, `||`, `!`
- [ ] `switch`
- [ ] `for` dongusu
- [ ] `break`
- [ ] `continue`

### Pratik

- [ ] Yas kontrolu yapan program
- [ ] Not ortalamasina gore sonuc yazdiran program
- [ ] 1'den 100'e kadar sayilari yazdiran program
- [ ] Tek/cift sayi kontrolu yapan program

### Notlar

```txt
Buraya 3. hafta notlarini yaz.
```

## 4. Hafta - Fonksiyonlar

- [ ] Fonksiyon tanimlama
- [ ] Parametre alan fonksiyon
- [ ] Deger donduren fonksiyon
- [ ] Birden fazla deger donduren fonksiyon
- [ ] Named return values
- [ ] Anonymous function
- [ ] `defer`

### Pratik

- [ ] Toplama fonksiyonu
- [ ] Ortalama hesaplayan fonksiyon
- [ ] Kullanici adini alip selamlama metni donduren fonksiyon
- [ ] Bolme islemi yapip sonuc ve hata donduren fonksiyon

### Notlar

```txt
Buraya 4. hafta notlarini yaz.
```

## 5. Hafta - Array, Slice ve Map

- [ ] Array mantigi
- [ ] Slice mantigi
- [ ] `append`
- [ ] Slice uzerinde dongu
- [ ] `range`
- [ ] Map tanimlama
- [ ] Map'e veri ekleme
- [ ] Map'ten veri okuma
- [ ] Map'ten veri silme

### Pratik

- [ ] Isimlerden olusan slice yaz
- [ ] Sayilar slice'indaki toplam degeri hesapla
- [ ] Kullanici adi ve yas tutan map yaz
- [ ] Basit telefon rehberi mantigi kur

### Notlar

```txt
Buraya 5. hafta notlarini yaz.
```

## 6. Hafta - Struct ve Method

- [ ] Struct nedir?
- [ ] Struct tanimlama
- [ ] Struct instance olusturma
- [ ] Struct field'larina erisme
- [ ] Method tanimlama
- [ ] Value receiver
- [ ] Pointer receiver

### Pratik

- [ ] `User` struct'i olustur
- [ ] `Product` struct'i olustur
- [ ] Kullanici bilgilerini yazdiran method yaz
- [ ] Urun fiyatina indirim uygulayan method yaz

### Notlar

```txt
Buraya 6. hafta notlarini yaz.
```

## 7. Hafta - Pointer ve Hata Yonetimi

- [ ] Pointer nedir?
- [ ] `&` operatoru
- [ ] `*` operatoru
- [ ] Pointer ile deger degistirme
- [ ] `error` tipi
- [ ] `errors.New`
- [ ] `fmt.Errorf`
- [ ] `if err != nil` kalibi

### Pratik

- [ ] Pointer ile sayi degerini degistiren fonksiyon yaz
- [ ] Hata donduren bolme fonksiyonu yaz
- [ ] Kullanici girisi kontrolu yapan hata yapisi kur

### Notlar

```txt
Buraya 7. hafta notlarini yaz.
```

## 8. Hafta - Interface

- [ ] Interface nedir?
- [ ] Interface tanimlama
- [ ] Struct'in interface'i otomatik karsilamasi
- [ ] Polymorphism mantigi
- [ ] Empty interface: `interface{}`
- [ ] Type assertion

### Pratik

- [ ] `Speaker` interface'i yaz
- [ ] Birden fazla struct ile ayni interface'i kullan
- [ ] Basit odeme sistemi interface'i tasarla

### Notlar

```txt
Buraya 8. hafta notlarini yaz.
```

## 9. Hafta - Dosya, JSON ve HTTP

- [ ] Dosya okuma
- [ ] Dosya yazma
- [ ] JSON encode
- [ ] JSON decode
- [ ] `net/http` paketi
- [ ] Basit HTTP server
- [ ] Route mantigi
- [ ] JSON response donme

### Pratik

- [ ] Bir `.txt` dosyasina veri yaz
- [ ] Bir `.txt` dosyasindan veri oku
- [ ] Struct'i JSON'a cevir
- [ ] Basit `/hello` endpoint'i yaz
- [ ] JSON donen `/users` endpoint'i yaz

### Notlar

```txt
Buraya 9. hafta notlarini yaz.
```

## 10. Hafta - Test, Module ve Proje Duzeni

- [ ] `go mod init`
- [ ] Package mantigi
- [ ] Public/private isimlendirme
- [ ] `go test`
- [ ] Unit test yazma
- [ ] Table-driven test
- [ ] Basit klasor duzeni

### Pratik

- [ ] Matematik fonksiyonlari icin test yaz
- [ ] String islemleri icin test yaz
- [ ] Kucuk bir package olustur

### Notlar

```txt
Buraya 10. hafta notlarini yaz.
```

## 11. Hafta - Goroutine ve Channel

- [ ] Goroutine nedir?
- [ ] `go` keyword'u
- [ ] `sync.WaitGroup`
- [ ] Channel nedir?
- [ ] Channel'a veri gonderme
- [ ] Channel'dan veri alma
- [ ] `select`
- [ ] Mutex temel mantigi

### Pratik

- [ ] Ayni anda iki fonksiyon calistir
- [ ] WaitGroup ile bekleme yap
- [ ] Channel ile veri gonder
- [ ] Basit worker pool mantigi kur

### Notlar

```txt
Buraya 11. hafta notlarini yaz.
```

## 12. Hafta - Mini Proje

Bir proje sec ve tamamla.

### Proje Secenekleri

- [ ] Konsol tabanli not alma uygulamasi
- [ ] Basit hesap makinesi
- [ ] Telefon rehberi
- [ ] Todo API
- [ ] JSON dosyasina kayit yapan kullanici sistemi

### Proje Checklist

- [ ] Proje konusu secildi
- [ ] Klasor yapisi olusturuldu
- [ ] `go mod init` calistirildi
- [ ] Ana veri modeli yazildi
- [ ] Temel fonksiyonlar yazildi
- [ ] Hata kontrolleri eklendi
- [ ] En az 3 test yazildi
- [ ] Program calistirildi
- [ ] README eklendi

### Proje Notlari

```txt
Buraya proje fikrini, hatalarini ve ogrendiklerini yaz.
```

## Gunluk Calisma Kaydi

| Tarih | Calisilan Konu | Sure | Ne Ogrendim? | Takildigim Yer |
| --- | --- | --- | --- | --- |
| YYYY-MM-DD | Ornek: Degiskenler | 30 dk |  |  |

## Sik Kullanilacak Komutlar

```bash
go version
go run main.go
go mod init proje_adi
go build
go test ./...
go fmt ./...
```

## Benim Kurallarim

- [ ] Her gun en az 20-30 dakika Go yazacagim
- [ ] Sadece okumayacagim, mutlaka kod yazacagim
- [ ] Hata mesajlarini okuyup anlamaya calisacagim
- [ ] Bitirmedigim konuyu isaretlemeyecegim
- [ ] Her hafta en az bir kucuk uygulama yazacagim

