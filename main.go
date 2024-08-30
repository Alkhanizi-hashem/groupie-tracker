package main

import "net/http"

func main() {
	http.Handle("/styles/",http.StripPrefix("/styles/",http.FileServer(http.Dir("styles"))))
	http.HandleFunc("/",homepage)
	http.HandleFunc("/artist",artistpage)
	http.HandleFunc("/error",errorpage)
	http.ListenAndServe(":8080",nil)
}