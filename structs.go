package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Artist struct {
	ID      int      `json:"id"`
	Image   string   `json:"image"`
	Name    string   `json:"name"`
	Members []string `json:"members"`
	Memb    string
	Memlen  string
	Year    int    `json:"creationDate"`
	Album   string `json:"firstAlbum"`
	Loc     string `json:"locations"`
	Con     string `json:"concertDates"`
	Rela    string `json:"relations"`
}

type Event struct {
	ID       int                 `json:"id"`
	Relation map[string][]string `json:"datesLocations"`
}

type ArtistPage struct {
	Image  string
	Name   string
	Text   Text
	Memlen string
	Year   int
}

type Text struct {
	YearText  string
	AlbumText string
	Members   []string
	Concerts  []string
}

type Bio struct {
	Name     string
	Members  []string
	Year     int
	Album    string
	Concerts map[string][]string
}

func ParseHomeAPI() []Artist {
	url := "https://groupietrackers.herokuapp.com/api/artists"
	as, err := http.Get(url)
	if err != nil {
		fmt.Print(err)
		return nil
	}
	defer as.Body.Close()
	data, err := io.ReadAll(as.Body)
	if err != nil {
		fmt.Print(err)
		return nil
	}
	var ar, ar1 []Artist
	ar1 = []Artist{
		{
			Name:    "TOOL",
			Image:   "https://upload.wikimedia.org/wikipedia/en/6/63/Tool_-_Lateralus.jpg",
			Year:    1990,
			Members: []string{"Maynard James Keenan", "Adam Jones", "Danny Carey", "Justin Chancellor"},
			Album:   "10-03-1992",
		},
		{
			Name:    "Ghost",
			Image:   "https://i.scdn.co/image/ab67616d0000b273a256ca1c8b636857574886fe",
			Year:    2006,
			Members: []string{"Tobias Forge", "Nameless Ghouls (Unknown)"},
			Memb:    "Tobias Forge\nNameless Ghouls (Unknown)",
			Album:   "18-10-2010",
			Memlen:  "9 Members",
		},
		{
			Name:    "Opeth",
			Image:   "https://i.scdn.co/image/ab67616d0000b2736a625dc58ebabb4aee9f97e0",
			Year:    1990,
			Members: []string{"Mikael Åkerfeldt", "Martín Méndez", "Fredrik Åkesson", "Joakim Svalberg", "Waltteri Väyrynen"},
			Album:   "15-05-1995",
		}}
	err = json.Unmarshal(data, &ar)
	ar = append(ar1, ar...)
	for i, j := range ar {
		if j.Memlen == "" {
			if len(j.Members) > 1 {
				ar[i].Memlen = fmt.Sprintf("%v Members", len(j.Members))
			} else {
				ar[i].Memlen = "Solo Artist"
			}
			for l, y := range j.Members {
				if l == 0 {
					ar[i].Memb += y
				} else {
					ar[i].Memb += "\n" + y
				}
			}
		}
	}
	if err != nil {
		fmt.Print(err)
		return nil
	}
	return ar
}

func ParseArtistAPI(a Artist) ArtistPage {
	var AP ArtistPage
	var bio Bio
	url := a.Rela
	if url != "" {
		as, _ := http.Get(url)
		defer as.Body.Close()
		data, err := io.ReadAll(as.Body)
		if err != nil {
			fmt.Print(err)
			os.Exit(1)
		}
		var api Event
		err = json.Unmarshal(data, &api)
		if err != nil {
			fmt.Print(err)
			os.Exit(1)
		}
		bio.Concerts = api.Relation
	}
	AP.Image = a.Image
	AP.Memlen = a.Memlen
	AP.Name = a.Name
	AP.Year = a.Year
	bio.Name = a.Name
	bio.Album = a.Album
	bio.Year = a.Year
	bio.Members = strings.Split(a.Memb, "\n")
	AP.Text = TextMaker(bio)
	return AP
}
