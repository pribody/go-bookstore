package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/pribody/go-bookstore/pkg/models"
	"github.com/pribody/go-bookstore/pkg/utils"
)

// var NewBook models.Book

func GetBook(w http.ResponseWriter, r *http.Request) {
	newBook := models.GetAllBooks()                    //Membuat Var newBook yang di isikan func GetAllBooks di package models (book.go)
	res, _ := json.Marshal(newBook)                    //Fungsi ini untuk translate Var newBook menjadi script Json agar bisa dikirim ke client
	w.Header().Set("content-Type", "application/json") //Mengatur header response agar client(Web. FE, Postman etc) tahu bahwa isinnya Json
	w.WriteHeader(http.StatusOK)                       //Mengirim status di client yang kebetulan contoh saat ini 200 status OK
	w.Write(res)                                       //Menulis Json hasil dari Marshal line 18 ke body response (postman bagian Body)
}

func GetBookById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)                       //Untuk memanggil fungsi map[sting]string yang berisi nilai path. Ex: /books/{bookId} dan URL /books/42, maka vars["bookId"] == "42".
	bookId := vars["bookId"]                  //Var bookId yang diisi value path dari hasil vars line 26
	ID, err := strconv.ParseInt(bookId, 0, 0) //strconv Akan mengubah string "BookId" menjadi Int
	if err != nil {                           //ID akan mengembalikan nilai true dari if condition & err (penggunaan BAKU) akan mengembalikan err (ERROR)
		fmt.Println("error while parsing") //nil berarti kosong, jadi jika err tidak sama dengan kosong (ber-isi error) maka akan menampilkan Println string line 29
	}
	bookDetails, _ := models.GetBookById(ID)           //Var bookDetails yang berisikan value dari GetBookById di package models(book.go)
	res, _ := json.Marshal(bookDetails)                //Fungsi ini untuk translate Var bookDetails menjadi script Json agar bisa dikirim ke client
	w.Header().Set("Content-Type", "application/json") //Mengatur header response agar client tahu bahwa isinya Json
	w.WriteHeader(http.StatusOK)                       //Mengirim status di client yang kebetulan saat ini menampilkan 200 ok tanpa menambahkan if condition selain status 200
	w.Write(res)                                       //Menulis hasil Json dari hasil Marshal line 32 ke body response (postman bagian Body)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	Book := &models.Book{}   //Var Book mengambil value dari pointer kosong Book di package models (book.go) dimana pointer& itu mengambil slice Judul saja(alamat) tidak dengan value(isi nya)
	utils.ParseBody(r, Book) //Memanggil fungsi dari ParseBody dari package utils agar bisa membaca slice Book yang kosong line 39 (pointer &)
	b := Book.CreateBook()   //Memanggil metode func CreatBook(Nama func saat ini disamakan antar package controllers  dengan models) dari package models (book.go)
	res, _ := json.Marshal(b)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)      //Memanggil fungsi map yang nanti akan menghasilkan path (/book/{bookId})
	bookId := vars["bookId"] // ✅ Map indexing yang benar

	// ✅ Tangani error saat parsing
	ID, err := strconv.ParseInt(bookId, 10, 64) //strconv Akan mengubah string "BookId" menjadi Int
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	book := models.DeleteBook(ID)

	// ✅ JSON marshal dan pengaturan header yang benar
	res, err := json.Marshal(book)
	if err != nil {
		http.Error(w, "Error marshalling response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json") // ✅ Typo diperbaiki
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	var Update = &models.Book{}
	utils.ParseBody(r, Update)
	vars := mux.Vars(r)
	bookId := vars["bookId"]
	ID, err := strconv.ParseInt(bookId, 0, 0)
	if err != nil {
		fmt.Println("error while parsing")
	}
	bookDetails, db := models.GetBookById(ID)
	if Update.Name != "" {
		bookDetails.Name = Update.Name

	}
	if Update.Author != "" {
		bookDetails.Author = Update.Author
	}
	if Update.Publication != "" {
		bookDetails.Publication = Update.Publication
	}
	db.Save(&bookDetails)
	res, _ := json.Marshal(bookDetails)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)

}
