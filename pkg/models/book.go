package models

import (
	"github.com/jinzhu/gorm"
	"github.com/pribody/go-bookstore/pkg/config"
)

var db *gorm.DB //Var db adalah variabel global yang pointer ke gorm.DB yang isi default struct seperti (id, craeted_at, updated_at & deleted_at)

type Book struct {
	gorm.Model         //Dengan menambahakan ini, maka pada vairabel global db line 8 akan otomatis menambahkan (id, created_at etc) ke dalam struct yang saat ini dibuat ke database gorm
	Name        string `json:"name"` //Penulisan: Variabel, type, backtik,json:""(setelah json titik dua tanpa harus pake spasi)
	Author      string `json:"author"`
	Publication string `json:"publication"`
}

func init() { //Fungsi init untuk mengaktifkan sync pada database gorm
	config.Connect()        //Membuka koneksi ke database misal (MySql, PostgreSql etc)
	db = config.GetDB()     //Membuat koneksi global dari package config.GetDB dan menyimpan koneksi database ke Variabel global db yang kita buat di line 8.
	db.AutoMigrate(&Book{}) //Otomatis membuat tabel dengan mengikuti struct yang sebelumnya kita buat line 10 (Yang jadi pembeda adalah nama tabel di database gorm pasti dengan huruf kecil di awal, bukan KAPITAL)
}

func (b *Book) CreateBook() *Book { //1.(b *Book) membuat b menempel lansung ke pointer *Book, 2 CreateBook() membuat nama func (Method) (Bebas mau dikasih nama apa), 3. *Book berfungsi untuk mengembalikan hasil inputan baru seletah melewati proses line 24 & 25 dan terakhir dikembalikan lagi ke line 23
	db.NewRecord(b) //Memeriksa input baru pada database(db line 8) gorm.DB. Ex: Jika ID sudah ada maka, proses akan false dan tidak diteruskan. Jika ID belum ada maka akan true dan proses input baru
	db.Create(&b)   //Akan menambahkan data baru ke database(db line 8) gorm.DB
	return b
}

func GetAllBooks() []Book {
	var Books []Book //Buat Var Books dengan diisi value struct dari slice []Book
	db.Find(&Books)  //Memanggil fungsi dengan aturan: Nama_Database.Find(Tabel apa yang mau dipanggil) untuk mencari semua data dari tabel books (ingat konsep pada line 20)
	return Books
}

func GetBookById(ID int64) (*Book, *gorm.DB) { //Buat func dengan param(id int),
	var getBook Book                              //Karena butuh objek kosong yang nantinya akan diisi pada line 37 &getBook dan dikirim ke database (db gorm.DB)
	result := db.Where("ID=?", ID).Find(&getBook) //Sama seperti MySql SELECT * FROM Book WHERE ID = 1/2/3/4 etc...
	return &getBook, result
}

func DeleteBook(ID int64) Book { //Struct Book
	var GetBook Book                      //Karena buuth objek kosong yang nantinya akan diisi pada line 43 &GetBook dan dikirim ke database (db gorm.DB)
	db.Where("ID=?", ID).Find(&GetBook)   //Ini mencari ID terlebih dahulu yang ingin dihapus
	db.Where("ID=?", ID).Delete(&GetBook) //Setelah ID berhasil dipanggil, maka langsung menjalankan perintah untuk menghapus ID tersebut
	return GetBook
}
