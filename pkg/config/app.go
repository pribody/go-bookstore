package config

import (
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

//Untuk baris ini 	_ "github.com/jinzhu/gorm/dialects/mysql" : Menggunakan underscore _ diawal itu seperti fungsi init pada package models di file book.go

var (
	db *gorm.DB
)

func Connect() {
	d, err := gorm.Open("mysql", "akhil:Axlesharma@12@tcp(127.0.0.1:3306)/simplerest?charset=utf8&parseTime=true&loc=Local") /*1. gorm.Open() Berfungsi untuk membuka koneksi ke Database (db *gorm.DB)
	2. Parameter pertama yaitu "mysql" : Mengarahakan gorm menggunakan driver mysql
	3. Parameter kedua "akhil:Axlesharma......" : Parameter alamat lengkap menuju ke mysql yang membutuhkan (user, Password, IP & nama databe "simplerest") atau bisa juga disebut DSN (Data Source Name)
	*/
	if err != nil {
		panic(err)
	}
	db = d //Simpan hasil koneksi d ke variabel db : dengan tujuan agar koneksi database ini bisa dipakai seluruh aplikasi (controller,models, routes etc...)
}
func GetDB() *gorm.DB {
	return db //Membuat func untuk mengembalikan Var db global di line 11 ke pointer *gorm.DB agar bisa dipakai ke seluruh aplikasi : jadi tinggal panggil nama func saja di (controller, models etc...)
}
