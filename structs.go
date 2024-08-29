package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Artist struct {
	ID      int      `json:"id"`
	Image   string   `json:"image"`
	Name    string   `json:"name"`
	Members []string `json:"members"`
	Year    int      `json:"creationDate"`
	Album   string   `json:"firstAlbum"`
	Loc string `json:"locations"`
	Con string `json:"concertDates"`
	Rela string `json:"relations"`
}

func ParseAPI() {
	url := "https://groupietrackers.herokuapp.com/api/artists"
	as, err := http.Get(url)
	if err != nil{
		fmt.Print(err)
		return
	}
	defer as.Body.Close()
	data,err:=io.ReadAll(as.Body)
	if err != nil{
		fmt.Print(err)
		return
	}
	var ar []Artist
	err = json.Unmarshal(data,&ar)
	if err !=nil {
		fmt.Print(err)
		return
	}
	fmt.Printf("Artist: %v\n%v",ar[0].Members,len(ar[0].Members))
}