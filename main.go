package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Destination struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Country       string  `json:"country"`
	Description   string  `json:"description"`
	ImageURL      string  `json:"imageUrl"`
	AverageRating float64 `json:"averageRating"`
}

var destinations = []Destination{
	{ID: "1", Name: "Lalibela", Country: "Ethiopia", Description: "Rock-hewn churches", ImageURL: "", AverageRating: 4.8},
	{ID: "2", Name: "Zanzibar", Country: "Tanzania", Description: "Beaches and spice tours", ImageURL: "", AverageRating: 4.6},
}

func getDestinations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(destinations)
}

func main() {
	http.HandleFunc("/destinations", getDestinations)
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
