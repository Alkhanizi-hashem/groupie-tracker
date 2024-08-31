package main

import (
	"html/template"
	"net/http"
	"strconv"
)

func homepage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r,"/error", http.StatusSeeOther)
		return
	}
	t,err:=template.ParseFiles("templates/home.html")
	if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ar := ParseHomeAPI()
	err = t.Execute(w,ar)
	if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func artistpage(w http.ResponseWriter,r *http.Request){
	if r.URL.Path != "/artist" {
		http.Redirect(w, r,"/error", http.StatusSeeOther)
		return
	}
	if r.Method!="POST"{
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	id,_:=strconv.Atoi(r.FormValue("ID"))
	Year,_:=strconv.Atoi(r.FormValue("Year"))
	ar1:= Artist {
		Album: r.FormValue("Album"),
		ABM: r.FormValue("Albums"),
		Year: Year,
		ID: id,
		Name: r.FormValue("Name"),
		Memb: r.FormValue("Memb"),
		Memlen: r.FormValue("Memlen"),
		Image: r.FormValue("Image"),
		Rela: r.FormValue("Rela"),
	}
	t,err:=template.ParseFiles("templates/artist.html")
	if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ar := ParseArtistAPI(ar1)
	err = t.Execute(w,ar)
	if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func errorpage(w http.ResponseWriter, r *http.Request){
	if r.URL.Path != "/error" {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}
	t, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, "")
}