# Go Egitim Plani

Bu dosya Go egitiminde izleyecegimiz ana sirayi belirler.
Detayli konu anlatimlari ve kod icindeki bolum yorumlari daha sonra ilgili ders dosyalarinda eklenecek.

## Egitim Yaklasimi

Senin Python, C ve C# gecmisin oldugu icin tamamen sifirdan ilerlemeyecegiz.
Her bolumde su sorulara odaklanacagiz:

- Bu konu Go'da nasil yazilir?
- Python/C/C#'tan farki nedir?
- Gercek kodda ne zaman kullanilir?
- Go tarzi temiz kullanim nasildir?

## Bolum 01 - Go'ya Giris

Klasor: `01_giris`

Konular:

- Go programinin temel yapisi
- `package main`
- `import`
- `func main()`
- `fmt.Println`
- `go run`
- Basit fonksiyon yazimi
- Birden fazla deger dondurme

Hedef:

- Basit bir Go dosyasini calistirabilmek
- Go'nun dosya ve calisma mantigini anlamak

## Bolum 02 - Degiskenler ve Tipler

Klasor: `02_degiskenler`

Konular:

- `var`
- `:=`
- `const`
- `string`
- `int`
- `float64`
- `bool`
- Zero value mantigi
- Type conversion

Hedef:

- Go'nun statik tip sistemine alismak
- Python'daki dinamik tiplerden farkini anlamak
- C/C#'taki tip mantigiyla benzerliklerini gormek

## Bolum 03 - Kontrol Yapilari

Klasor: `03_kontrol_yapilari`

Konular:

- `if`
- `else`
- `else if`
- `switch`
- `for`
- `break`
- `continue`
- `%` operatoru
- Mantiksal operatorler

Hedef:

- Karar mekanizmalari kurmak
- Tekrar eden islemleri dongulerle yazmak
- `switch` ile temiz secim yapilari kurmak

## Bolum 04 - Fonksiyonlar

Klasor: `04_fonksiyonlar`

Konular:

- Fonksiyon tanimlama
- Parametre alma
- Deger dondurme
- Birden fazla deger dondurme
- Named return values
- Anonymous function
- `defer`
- Fonksiyonlari kucuk ve okunur tutma

Hedef:

- Kod tekrarini azaltmak
- Go'da fonksiyon tasarimi mantigini oturtmak

## Bolum 05 - Hata Yonetimi

Klasor: `05_hata_yonetimi`

Konular:

- `error` tipi
- `errors.New`
- `fmt.Errorf`
- `if err != nil`
- Hata donduren fonksiyonlar
- Erken return mantigi

Hedef:

- Go'nun exception kullanmayan hata yonetimini anlamak
- Hatalari acik ve okunur sekilde kontrol etmek

## Bolum 06 - Array, Slice ve Map

Klasor: `06_veri_yapilari`

Konular:

- Array
- Slice
- `append`
- `len`
- `cap`
- `range`
- Map
- Map'te okuma, ekleme, silme
- Slice ve map'in pratik farklari

Hedef:

- Liste ve sozluk benzeri yapilari Go'da kullanmak
- Python list/dict ile Go slice/map farklarini anlamak

## Bolum 07 - Struct ve Method

Klasor: `07_struct_method`

Konular:

- `struct`
- Field tanimlama
- Struct instance olusturma
- Method yazma
- Value receiver
- Pointer receiver
- Constructor benzeri fonksiyonlar

Hedef:

- Go'da class yerine struct ve method mantigini kavramak
- C# OOP gecmisini Go'nun sade modeline uyarlamak

## Bolum 08 - Pointer

Klasor: `08_pointer`

Konular:

- Pointer nedir?
- `&`
- `*`
- Pointer ile deger degistirme
- Struct pointer kullanimi
- Ne zaman pointer kullanilir?

Hedef:

- C'den tanidik pointer mantigini Go'daki daha guvenli haliyle kullanmak

## Bolum 09 - Interface

Klasor: `09_interface`

Konular:

- Interface tanimlama
- Struct'in interface'i otomatik karsilamasi
- Polymorphism
- Kucuk interface tasarimi
- `interface{}` ve `any`
- Type assertion

Hedef:

- Go'da soyutlama mantigini anlamak
- C# interface mantigindan farklarini gormek

## Bolum 10 - Package, Module ve Proje Duzeni

Klasor: `10_package_module`

Konular:

- `go mod init`
- Package mantigi
- Import path
- Public/private isimlendirme
- Klasor yapisi
- `go build`
- `go fmt`
- `go vet`

Hedef:

- Tek dosyadan cikarak duzenli Go projesi kurmak

## Bolum 11 - Dosya ve JSON Islemleri

Klasor: `11_dosya_json`

Konular:

- Dosya okuma
- Dosya yazma
- `os` paketi
- `encoding/json`
- Struct to JSON
- JSON to struct
- JSON tag'leri

Hedef:

- Programin dis dunyayla veri alisverisi yapmasini saglamak

## Bolum 12 - HTTP Server ve API

Klasor: `12_http_api`

Konular:

- `net/http`
- Handler fonksiyonlari
- Route mantigi
- Query parametreleri
- JSON response
- HTTP status code
- Basit REST mantigi

Hedef:

- Basit bir backend API yazabilmek

## Bolum 13 - Test Yazma

Klasor: `13_test`

Konular:

- `testing` paketi
- Unit test
- Table-driven test
- Test dosya isimlendirme
- `go test`
- Basit benchmark girisi

Hedef:

- Yazilan kodun dogru calistigini otomatik kontrol etmek

## Bolum 14 - Goroutine ve Channel

Klasor: `14_concurrency`

Konular:

- Goroutine
- `go` keyword'u
- `sync.WaitGroup`
- Channel
- Buffered/unbuffered channel
- `select`
- Mutex temel mantigi

Hedef:

- Ayni anda birden fazla isin nasil yonetildigini anlamak

## Bolum 15 - Context ve Gercek Backend Aliskanliklari

Klasor: `15_context_backend`

Konular:

- `context.Context`
- Timeout
- Cancellation
- Request lifecycle
- Graceful shutdown fikri
- Config/env okuma

Hedef:

- Go backend kodunda sik gorulen profesyonel kaliplara giris yapmak

## Bolum 16 - Mini Proje

Klasor: `16_mini_proje`

Proje secenekleri:

- Konsol tabanli not alma uygulamasi
- Telefon rehberi
- Todo API
- JSON dosyasina kayit yapan kullanici sistemi
- Basit banka/ATM simulatörü

Hedef:

- Ogrendigimiz konulari tek bir projede birlestirmek

## Bolum 17 - Tekrar ve Kod Incelemesi

Klasor: `17_tekrar`

Konular:

- Kod okunabilirligi
- Fonksiyonlari ayirma
- Hata yonetimini temizleme
- Gereksiz tekrar azaltma
- Test eksiklerini bulma
- Go tarzi refactor

Hedef:

- Sadece calisan degil, okunabilir ve bakimi kolay Go kodu yazmak

## Ilerleme Sirasi

1. `01_giris`
2. `02_degiskenler`
3. `03_kontrol_yapilari`
4. `04_fonksiyonlar`
5. `05_hata_yonetimi`
6. `06_veri_yapilari`
7. `07_struct_method`
8. `08_pointer`
9. `09_interface`
10. `10_package_module`
11. `11_dosya_json`
12. `12_http_api`
13. `13_test`
14. `14_concurrency`
15. `15_context_backend`
16. `16_mini_proje`
17. `17_tekrar`

## Kod Dosyalarinda Kullanacagimiz Bolumleme

Sonraki adimda her ders dosyasini su sekilde bolum bolum ayiracagiz:

```go
// 1. Bolum: Degisken tanimlama

// 2. Bolum: Kosul kullanimi

// 3. Bolum: Dongu kullanimi

// 4. Bolum: Pratik gorev
```

Bu bolumleme sayesinde her dosyada hangi kodun hangi konuya ait oldugu net olacak.

