package routes

import (
	"github.com/gorilla/mux"
	"github.com/pribody/go-bookstore/pkg/controllers"
)

var RegisterBookStoreRoutes = func(router *mux.Router) { //Membuat sebuah Var bernama RegisterBookStoreRoutes dan diisikan dengan func, jadi penggunaan berbeda dengan func yang biasanya.
	router.HandleFunc("/book/", controllers.CreateBook).Methods("POST") //1.router.HandleFunc memanggil fungsi untuk membuat sebuah path pada url http berisi "/book/"" 2. Yang diambil dari package controllers dengan sebuah func CreateBook 3. Method("POST") berfungsi untuk membatasi request(POST, GET, PUT & DELETE) dari client (Postman, FE, Browser etc..) untuk menghindari error.
	router.HandleFunc("/book/", controllers.GetBook).Methods("GET")
	router.HandleFunc("/book/{bookId}", controllers.GetBookById).Methods("GET")
	router.HandleFunc("/book/{bookId}", controllers.UpdateBook).Methods("PUT")
	router.HandleFunc("/book/{bookId}", controllers.DeleteBook).Methods("DELETE")
}
