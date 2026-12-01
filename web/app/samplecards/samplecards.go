package samplecards

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SampleCard struct {
	Key             string `json:"key"`
	BackgroundColor string `json:"backgroundColor"`
	Icon            string `json:"icon"`
	Title           string `json:"title"`
	SkillLevel      int    `json:"skillLevel"`
}

func CreateSampCards() []SampleCard {
	var cards []SampleCard

	card := SampleCard{"1", "#39c4f6", "fa-basketball-ball", "Basketball", 1}
	cards = append(cards, card)

	card = SampleCard{"2", "#39c4f6", "fa-volleyball-ball", "Beach Volleyball", 2}
	cards = append(cards, card)

	card = SampleCard{"4", "#39c4f6", "fa-football-ball", "Football", 1}
	cards = append(cards, card)

	card = SampleCard{"5", "#39c4f6", "fa-futbol", "Soccer", 2}
	cards = append(cards, card)

	card = SampleCard{"6", "#39c4f6", "fa-dove", "Yoga", 1}
	cards = append(cards, card)

	//cards with green color
	card = SampleCard{"8", "#8BBE8C", "fa-box-open", "Special Event", 1}
	cards = append(cards, card)

	card = SampleCard{"9", "#8BBE8C", "fa-hiking", "Hiking", 3}
	cards = append(cards, card)

	card = SampleCard{"10", "#8BBE8C", "fa-bicycle", "Mountain Biking", 1}
	cards = append(cards, card)

	card = SampleCard{"11", "#8BBE8C", "fa-child", "Pickleball", 2}
	cards = append(cards, card)

	card = SampleCard{"12", "#8BBE8C", "fa-ring", "Spikeball", 2}
	cards = append(cards, card)

	card = SampleCard{"13", "#8BBE8C", "fa-racquet", "Tennis", 2}
	cards = append(cards, card)

	card = SampleCard{"14", "#8BBE8C", "fa-users", "Ultimate Frisbee", 1}
	cards = append(cards, card)

	card = SampleCard{"15", "#8BBE8C", "fa-baseball", "Wiffleball", 2}
	cards = append(cards, card)

	//These cards are grayed out on the final page, keep them brighter for now
	card = SampleCard{"16", "#d8e46f", "fa-mountain", "Climbing", 1}
	cards = append(cards, card)

	card = SampleCard{"17", "#d8e46f", "fa-golf-ball", "Golf", 2}
	cards = append(cards, card)

	card = SampleCard{"18", "#d8e46f", "fa-hockey-sticks", "Hockey", 1}
	cards = append(cards, card)

	card = SampleCard{"19", "#d8e46f", "fa-dumbbell", "Lifting", 2}
	cards = append(cards, card)

	card = SampleCard{"20", "#d8e46f", "fa-running", "Running", 2}
	cards = append(cards, card)

	card = SampleCard{"21", "#d8e46f", "fa-skiing", "Ski", 2}
	cards = append(cards, card)

	card = SampleCard{"22", "#d8e46f", "fa-snowboarding", "Snowboard", 1}
	cards = append(cards, card)

	card = SampleCard{"23", "#d8e46f", "fa-racquet", "Squash", 1}
	cards = append(cards, card)

	return cards
}

// Handler for our sample cards page.
func Handler(ctx *gin.Context) {
	cardsToSend := CreateSampCards()
	//cardsString := fmt.Sprintf("%+v", cardsToSend)

	cardsJSON, _ := json.Marshal(cardsToSend)
	cardsString := fmt.Sprintf("%v", string(cardsJSON))

	ctx.String(http.StatusOK, cardsString)
}
