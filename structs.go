package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Artist struct {
	ID      int      `json:"id"`
	Image   string   `json:"image"`
	Name    string   `json:"name"`
	Members []string `json:"members"`
	Memb string
	Memlen string
	Year    int      `json:"creationDate"`
	Album   string   `json:"firstAlbum"`
	Loc string `json:"locations"`
	Con string `json:"concertDates"`
	Rela string `json:"relations"`
}

type Event struct {
	ID int `json:"id"`
	Relation map[string][]string `json:"datesLocations"`
}

type APIResponse struct {
	Index []Event `json:"index"`
}

type ArtistPage struct {
	Image   string   
	Name    string
	Memb string
	Memlen string
	Year    int    
	Album   string
	Concerts string
}

func ParseHomeAPI() []Artist {
	url := "https://groupietrackers.herokuapp.com/api/artists"
	as, err := http.Get(url)
	if err != nil{
		fmt.Print(err)
		return nil
	}
	defer as.Body.Close()
	data,err:=io.ReadAll(as.Body)
	if err != nil{
		fmt.Print(err)
		return nil
	}
	var ar []Artist
	err = json.Unmarshal(data,&ar)
	for i,j:= range ar{
		if len(j.Members) > 1 {
			ar[i].Memlen=fmt.Sprintf("%v Members",len(j.Members))
		} else {
			ar[i].Memlen="Solo Artist"
		}
		for _,y:= range j.Members{
			ar[i].Memb+="["+y+"]"+"\n"
		}
	}
	if err !=nil {
		fmt.Print(err)
		return nil
	}
	return ar
}

func ParseArtistAPI(a Artist) ArtistPage {
url:=a.Rela
as, err := http.Get(url)
	if err != nil{
		fmt.Print(err)
		os.Exit(1)
	}
	defer as.Body.Close()
	data,err:=io.ReadAll(as.Body)
	if err != nil{
		fmt.Print(err)
		os.Exit(1)
	}
	var api APIResponse
	err = json.Unmarshal(data,&api)
	if err != nil{
		fmt.Print(err)
		os.Exit(1)
	}
	var AP ArtistPage
	for _,event := range api.Index{
		if event.ID == a.ID{
			AP.Album = a.Album
			AP.Image = a.Image
			AP.Memb = a.Memb
			AP.Memlen = a.Memlen
			AP.Name = a.Name
			AP.Year = a.Year
			for i,j := range event.Relation{
				AP.Concerts+=i+":\n"
				for _,h := range j{
					AP.Concerts+=h+"\n"
				}
			}
			break
		}
	}
	return AP
}