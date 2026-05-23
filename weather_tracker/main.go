package main

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"strings"
)

type apiConfig struct {
	OpenWeatherMapApiKey string `json:"OpenWeatherMapApiKey"`
}

type weatherData struct {
	Name string `json:"name"`
	Main struct {
		Temperature float64 `json:"temp"`
	} `json:"main"`
}

// Load API key from .apiConfig file
func loadApiConfig(filename string) (apiConfig, error) {

	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return apiConfig{}, err
	}

	var config apiConfig

	err = json.Unmarshal(bytes, &config)
	if err != nil {
		return apiConfig{}, err
	}

	return config, nil
}

// Simple hello route
func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!"))
}

// Fetch weather data from OpenWeatherMap
func query(city string) (weatherData, error) {

	config, err := loadApiConfig(".apiConfig")
	if err != nil {
		return weatherData{}, err
	}

	url := "https://api.openweathermap.org/data/2.5/weather?q=" +
		city +
		"&appid=" +
		config.OpenWeatherMapApiKey +
		"&units=metric"

	resp, err := http.Get(url)
	if err != nil {
		return weatherData{}, err
	}
	defer resp.Body.Close()

	var data weatherData

	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return weatherData{}, err
	}

	return data, nil
}

func main() {

	http.HandleFunc("/hello", hello)

	http.HandleFunc("/weather/", func(w http.ResponseWriter, r *http.Request) {

		city := strings.TrimPrefix(r.URL.Path, "/weather/")

		if city == "" {
			http.Error(w, "City not provided", http.StatusBadRequest)
			return
		}

		data, err := query(city)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		json.NewEncoder(w).Encode(data)
	})

	http.ListenAndServe(":8080", nil)
}