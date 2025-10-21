package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/pribody/go-bookstore/pkg/routes"
)

func main() {
	r := mux.NewRouter()              //Membuat Var r untuk menampung value dari Router baru menggunakan package gorilla/mux
	routes.RegisterBookStoreRoutes(r) //Mengambil semua path,url atau enpoint dari package routes.RegisterBookStoreRoutes ke dalam Var r

	log.Println("Server running at http://localhost:9010") //Memunculkan pesan log (fungsi dari package log yang di import) ke terminal ketika hit go run main.go : 2025/10/20 09:16:18 Server running at http://localhost:9010
	log.Fatal(http.ListenAndServe("localhost:9010", r))    /*Ini untuk menyalakan server Go dan pengaturan localhost disini
	1. http.ListenAndServe adalah sebuah fungsi dari package http untuk menjalankan server HTTP
	2. localhost:9010 adalah alamat dan port tempat server dijalankan
	3. r adalah router yang mengatur semua rute/path/URL di apliaksi (Postman, Web, FE) */
}
