package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

type Recommendation struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func handleRecommendations(w http.ResponseWriter, r *http.Request) {
	// Enable CORS for testing
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	disabilityType := strings.ToLower(r.URL.Query().Get("type"))
	query := strings.ToLower(r.URL.Query().Get("query"))

	var results []Recommendation

	// Simple hardcoded/keyword logic
	if disabilityType == "visual" {
		if strings.Contains(query, "read") || strings.Contains(query, "book") {
			results = append(results, Recommendation{Title: "Screen Reader", Description: "Use TalkBack on Android or VoiceOver on iOS."})
			results = append(results, Recommendation{Title: "Audiobooks", Description: "Audible or LibriVox are great for reading."})
		} else {
			results = append(results, Recommendation{Title: "Be My Eyes", Description: "App connecting blind and low-vision people with sighted volunteers."})
		}
	} else if disabilityType == "mobility" {
		results = append(results, Recommendation{Title: "Voice Access", Description: "Control your device hands-free using voice commands."})
	} else if disabilityType == "hearing" {
		results = append(results, Recommendation{Title: "Live Transcribe", Description: "Real-time transcription of speech to text."})
	} else if disabilityType == "cognitive" {
		results = append(results, Recommendation{Title: "Task Reminders", Description: "Use Google Keep for simple, color-coded task management."})
	}

	// Fallback if no specific keywords match
	if len(results) == 0 {
		results = append(results, Recommendation{Title: "General Accessibility Support", Description: "Please contact local support services for specialized assistance."})
	}

	json.NewEncoder(w).Encode(results)
}

func main() {
	http.HandleFunc("/api/recommendations", handleRecommendations)
	
	// Use environment variable for port (Required for cloud deployment)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	http.ListenAndServe(":"+port, nil)
}