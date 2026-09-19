package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("error. status code: ", resp.StatusCode)
		return
	}

	var artists []JSONartist
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&artists)
	if err != nil {
		fmt.Println("falure to decode: ", err)
		return
	}

	// fmt.Println(len(artists))
	if len(artists) == 0 {
		fmt.Println("returned empty JSON")
		return
	}

	// Load locations API
	respLoc, err := http.Get("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	defer respLoc.Body.Close()

	if respLoc.StatusCode != http.StatusOK {
		fmt.Println("error. status code: ", resp.StatusCode)
		return
	}

	var locations JSONlocationIndex
	decoder = json.NewDecoder(respLoc.Body)
	err = decoder.Decode(&locations)
	if err != nil {
		fmt.Println("falure to decode: ", err)
		return
	}

	if len(artists) == 0 {
		fmt.Println("returned empty JSON")
		return
	}

	fmt.Println(len(locations.Index))
	fmt.Println(locations.Index[0])

	for _, location := range locations.Index {
		fmt.Println(location.Locations)
	}

	if len(locations.Index) != len(artists) {
		fmt.Printf(
			"length mismatch: %d artists, %d locations\n",
			len(artists),
			len(locations.Index),
		)
		return
	}

	for i, location := range locations.Index {
		if artists[i].ID != location.ID {
			fmt.Printf(
				"ID mismatch at index %d: artist ID %d, location ID %d\n",
				i,
				artists[i].ID,
				location.ID,
			)
			return
		}
	}

	fmt.Println("All artist and location IDs match")

}

type JSONartist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type JSONlocationIndex struct {
	Index []JSONlocation `json:"index"`
}

type JSONlocation struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}
