package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type URL struct{
	ID string  `json:"id"`
	OriginalURL string  `json:"original_url"`
	ShortURL string `json:"short_url"`
	CreationDate string `json:"creation_date"`
}

var urlDB = make(map[string] URL)

func generateShortURL( OriginalURL string) string {
	hasher :=md5.New()
	hasher.Write([]byte(OriginalURL))
	data :=hasher.Sum(nil)
	hash :=hex.EncodeToString(data)
	return hash[:8]

}

func createURL(originalURL string) string {
	shortURL := generateShortURL(originalURL)
	id := shortURL
	urlDB[id] = URL{
		ID:          id,
		OriginalURL: originalURL,
		ShortURL:    shortURL,
		CreationDate: time.Now().Format(time.RFC3339),
	}
	return shortURL
}

func getURL(id string)(URL, error){
	url, exists := urlDB[id]
	if !exists {
		return URL{}, fmt.Errorf("URL not found")
	}
	return url, nil
}

func ShortURLHandler(w http.ResponseWriter, r *http.Request){
	var data struct{
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	shortURL := createURL(data.URL)
	// fmt.Fprint(w, shortURL)
	response := struct{
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL,
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
func redirectHandler(w http.ResponseWriter, r *http.Request){
	id := r.URL.Path[len("/redirect/"):]
	url, err :=getURL(id)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func main(){
	fmt.Println("Hello, URL Shortener!")
	// OriginalURL := "https://github.com/"
	// shortURL := createURL(OriginalURL)
	// fmt.Println("Shortened URL:", shortURL)

	fmt.Println("Starting server on port 3000...")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w,"Hello World")
	})
	http.HandleFunc("/shorten", ShortURLHandler)
	// http://localhost:3000/shorten in postname with raw data {"url":"<original_url>"}
	http.HandleFunc("/redirect/", redirectHandler)
	// http://localhost:3000/redirect/{code from shorten} in postname

	//url is accessed via http://localhost:3000/{shortURL}
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}



}

