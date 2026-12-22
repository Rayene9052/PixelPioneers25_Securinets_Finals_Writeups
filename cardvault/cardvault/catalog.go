package main

import "net/http"

type Listing struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Price       int    `json:"price"`
	Rarity      string `json:"rarity"`
	Run         string `json:"run"`
	Stock       string `json:"stock"`
	Description string `json:"description"`
	Back        string `json:"back"`
	Image       string `json:"image"`
}

// The Ace of Spades is the only flag listing.
var catalog = []Listing{
	{ID: "common-card-1", Code: "CV / 001", Name: "Two of Diamonds", Price: 5, Rarity: "Common", Run: "Run of 500", Stock: "330 gsm Cotton", Description: "Crisp ivory stock held against quiet studio shadow.", Back: "First reserve study exploring high-contrast light across uncoated rag board.", Image: "/card-001.jpg"},
	{ID: "common-card-2", Code: "CV / 002", Name: "Nocturne Back", Price: 5, Rarity: "Common", Run: "Run of 500", Stock: "330 gsm Linen", Description: "Engraved card backs arrayed on dark matte wood.", Back: "Fine monochrome line engraving inspired by nineteenth-century parlor decks.", Image: "/card-002.jpg"},
	{ID: "rare-card-1", Code: "CV / 003", Name: "Tarot & Quill", Price: 50, Rarity: "Rare", Run: "Run of 150", Stock: "350 gsm Archival", Description: "Antique tarot stock alongside a feather quill.", Back: "A warm charcoal plate recalling hand-catalogued private study archives.", Image: "/card-003.jpg"},
	{ID: "rare-card-2", Code: "CV / 004", Name: "The Joker", Price: 50, Rarity: "Rare", Run: "Run of 150", Stock: "350 gsm Matte", Description: "The wild edition isolated against a shadow-washed ground.", Back: "A study balancing quiet ornament with deep negative space.", Image: "/card-004.jpg"},
	{ID: "rare-card-3", Code: "CV / 005", Name: "King of Spades", Price: 50, Rarity: "Rare", Run: "Run of 150", Stock: "400 gsm Core Dyed", Description: "A low-key court study emerging from obsidian dark.", Back: "Heavyweight duplex board with a subtle matte finish.", Image: "/card-005.jpg"},
	{ID: "flag-of-spades", Code: "CV / 006", Name: "Ace of Spades", Price: 1000000, Rarity: "Ultra Rare", Run: "Run of 25", Stock: "400 gsm Cotton Core", Description: "A monochrome flagship specimen, stripped to pure form.", Back: "The centerpiece of Reserve 001, numbered on the lower border.", Image: "/card-006.jpg"},
}

var catalogByID = func() map[string]Listing {
	byID := make(map[string]Listing, len(catalog))
	for _, listing := range catalog {
		byID[listing.ID] = listing
	}
	return byID
}()

func (a *app) listingsHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, catalog)
}
