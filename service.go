package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync/atomic"
)

type Book struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Author string  `json:"author"`
	Genre  string  `json:"genre"`
	Rating float64 `json:"rating"`
}

var BooksDB = make(map[int]Book) // used map to store books
var Id int64 = 0

func AddBook(response http.ResponseWriter, request *http.Request) {

	newBook := Book{}
	defer request.Body.Close()

	err := json.NewDecoder(request.Body).Decode(&newBook)
	if err != nil {
		http.Error(response, "failed to parse body", http.StatusInternalServerError)
		return
	}

	id := atomic.AddInt64(&Id, 1)
	//getting unique id incremented by 1 each time
	newBook.ID = id
	BooksDB[int(newBook.ID)] = newBook

	response.Header().Set("Content-Type", "application/json")
	resp := map[string]any{
		"success": true,
		"message": "Book added successfully",
	}

	err = json.NewEncoder(response).Encode(&resp)
	if err != nil {
		http.Error(response, "failed to parse json", http.StatusInternalServerError)
		return
	}

}

func UpdateBook(response http.ResponseWriter, request *http.Request) {
	book := Book{}

	defer request.Body.Close()

	err := json.NewDecoder(request.Body).Decode(&book)
	if err != nil {
		http.Error(response, "failed to parse body", http.StatusInternalServerError)
		return
	}

	BooksDB[int(book.ID)] = book

	err = json.NewEncoder(response).Encode(BooksDB[int(book.ID)])
	if err != nil {
		http.Error(response, "failed to parse json", http.StatusInternalServerError)
		return
	}

}
func DeleteBook(response http.ResponseWriter, request *http.Request) {

	str := request.PathValue("id")
	id, err := strconv.Atoi(str)
	if err != nil {
		http.Error(response, "invalid book id", http.StatusBadRequest)
		return
	}

	_, ok := BooksDB[id]
	if !ok {
		http.Error(response, "Book not found", http.StatusNotFound)
		return
	}

	delete(BooksDB, id)

	response.WriteHeader(http.StatusNoContent)

}
func GetBook(response http.ResponseWriter, request *http.Request) {
	str := request.PathValue("id")
	id, err := strconv.Atoi(str)
	if err != nil {
		http.Error(response, "invalid book id", http.StatusBadRequest)
		return
	}

	_, ok := BooksDB[id]
	if !ok {
		http.Error(response, "book not found", http.StatusNotFound)
		return
	}

	err = json.NewEncoder(response).Encode(BooksDB[id])
	if err != nil {
		http.Error(response, "failed to parse json", http.StatusInternalServerError)
		return
	}

}
func GetAllBooks(response http.ResponseWriter, request *http.Request) {
	err := json.NewEncoder(response).Encode(BooksDB)
	if err != nil {
		http.Error(response, "failed to parse json", http.StatusInternalServerError)
		return
	}
}
