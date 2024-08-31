package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Bio struct {
	Name     string
	Members  []string
	Year     int
	Album    string
	Concerts map[string][]string
}

func ParaMaker(artist Bio) string {
	var paragraph strings.Builder

	// Determine if the artist is a solo or a band
	if len(artist.Members) == 1 {
		paragraph.WriteString(fmt.Sprintf("%s is a solo artist who began their musical journey in %d. \n", artist.Name, artist.Year))
	} else {
		paragraph.WriteString(fmt.Sprintf("%s is a band formed in %d, consisting of members: \n %s ", artist.Name, artist.Year, strings.Join(artist.Members, ", ")))
	}

	// Add information about the first album
	paragraph.WriteString(fmt.Sprintf("Their first album was released on %s. \n", artist.Album))

	// Handle concerts sorting and formatting
	if len(artist.Concerts) > 0 {
		paragraph.WriteString("Here are some of their recent concerts:\n")
		for location, dates := range artist.Concerts {
			// Sort the concert dates from newest to oldest
			sort.Slice(dates, func(i, j int) bool {
				dateFormat := "02-01-2006" // Adjusted date format for dd-mm-yyyy
				dateI, _ := time.Parse(dateFormat, dates[i])
				dateJ, _ := time.Parse(dateFormat, dates[j])
				return dateI.After(dateJ)
			})

			// Format the sorted concerts
			paragraph.WriteString(fmt.Sprintf("In %s: %s.\n", location, strings.Join(dates, ", ")))
		}
	}

	return paragraph.String()
}
