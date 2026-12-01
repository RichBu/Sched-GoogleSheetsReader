package samplevenues

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LocationType struct {
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}

type SampleVenue struct {
	Name         string       `json:"name"`
	Address      string       `json:"address"`
	Location     LocationType `json:"location"`
	Pictures     []string     `json:"pictures"`
	OpeningHours string       `json:"openingHours"`
	CanReserve   bool         `json:"canReserve"`
	PhoneNumber  string       `json:"phoneNumber"`
	Distance     string       `json:"0.5 miles"`
}


func CreateSampleVenue(venueNum int) SampleVenue {
	var newVenue SampleVenue
	switch venueNum {
	case 0:
		picture1 := "https://d3qi0qp55mx5f5.cloudfront.net/architecture/i/locations/large_images/Quad_1892_Large.gif.png?mtime=1394829833"
		picture2 := "https://d3qi0qp55mx5f5.cloudfront.net/architecture/i/locations/large_images/Quad_1892_Large.gif.png?mtime=1394829833"
		var pictures []string
		pictures = append(pictures, picture1)
		pictures = append(pictures, picture2)
		location := LocationType{41.7898, -87.5987}
		newVenue = SampleVenue{ "UChicago Quad", "1100 E 58th St, Chicago", location, pictures, "9:00 AM - 6:00 PM", true, "123-456-7890", "0.5 miles"}		
	case 1:
		picture1 := "https://lh3.googleusercontent.com/p/AF1QipNpMqB7yx-bB6T4e9iQitflngbGU1uYdNWb5ivf=s680-w680-h510"
		picture2 := "https://lh3.googleusercontent.com/p/AF1QipNdzQVZp0ZuHP957NS6xsTf3wws_-Gj7O06_r72=s680-w680-h510"
		picture3 := "https://lh3.googleusercontent.com/p/AF1QipOr31rSKeZMtnbgbeIcP5mqTxaQykPEFgn58RA=s680-w680-h510"
		var pictures []string
		pictures = append(pictures, picture1)
		pictures = append(pictures, picture2)
		pictures = append(pictures, picture3)
		location := LocationType{41.9148113, -87.6251085}
		newVenue = SampleVenue{ "North Ave. Beach", "1600 N. Lake Shore Dr, Chicago", location, pictures, "6:00 AM - 11:00 PM", true, "312-742-3776", "5.5 miles"}		
	case 2:
		picture1 := "https://lh3.googleusercontent.com/p/AF1QipNWT1zlZJjBr6D7nwL7z3oAIUxVUy6WdOlCjyJ6=s1360-w1360-h1020"
		var pictures []string
		pictures = append(pictures, picture1)
		location := LocationType{41.89717545, -87.6178865660138}
		newVenue = SampleVenue{ "Lake Shore Park Tennis Courts", "808 N. Lake Shore Dr, Chicago", location, pictures, "9:00 AM - 9:00 PM", true, "312-742-3000", "4.5 miles"}		
	}
	return newVenue
}

func CreateVenues() []SampleVenue {
	var venues []SampleVenue
	const endVal = 3
	for i:=0; i<endVal; i++ {
		venues = append(venues, CreateSampleVenue(i) )
	}
	return venues
}

// Handler for our sample venues page.
func Handler(ctx *gin.Context) {
	venuesToSend := CreateVenues()
	venuesJSON, _ := json.Marshal(venuesToSend)
	venuesString := fmt.Sprintf("%v", string(venuesJSON))

	ctx.String(http.StatusOK, venuesString)
}
