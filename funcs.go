package main

import (
	"html/template"
	"net/http"
)

func homepage(w http.ResponseWriter, r *http.Request) {
	t,err:=template.ParseFiles("templates/home.html")
	if err != nil{
		return
	}
	ar := ParseAPI()
	err = t.Execute(w,ar)
	if err != nil{
		return
	}
}