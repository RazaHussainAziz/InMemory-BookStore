package main

import "net/http"

func main() {

	http.HandleFunc("GET /books/{id}", GetBook)
	http.HandleFunc("GET /books", GetAllBooks)
	http.HandleFunc("POST /books", AddBook)
	http.HandleFunc("DELETE /books/{id}", DeleteBook)
	http.HandleFunc("PUT /books", UpdateBook)
	http.ListenAndServe(":3000", nil)
}
