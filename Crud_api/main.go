package main

import (
	"fmt"
	"log"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"github.com/gorilla/mux"
)

type Movie struct{
	ID string `json:"id"`
	Isbn string `json:"isbn"`
	Title string `json:"title"`
	Director *Director `json:"director"`
}

type Director struct{
	FirstName string `json:"firstname"`
	LastName string `json:"lastname"`
}

var movies []Movie

func getMovies(w http.ResponseWriter , r *http.Request){
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(movies)
}

func deleteMovie(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)
	for index, item := range movies {
		if item.ID == params["id"]{
			movies = append(movies[:index], movies[index +1:]...)
		}
	}

	json.NewEncoder(w).Encode(movies)

}

func getMovie(w http.ResponseWriter , r *http.Request){
	w.Header().Set("Content-Type","application/json")
	params :=mux.Vars(r)

	for _, item := range movies{
		if item.ID == params["id"]{
			json.NewEncoder(w).Encode(item)
			break
		}
	}
}

func updateMovie(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	for index, item := range movies{
		if item.ID == params["id"]{
			movies = append( movies[:index], movies[index+1:]...)
			var movie Movie
			_ = json.NewDecoder(r.Body).Decode(&movie)
			movie.ID = params["id"]
			movies = append(movies, movie)
			json.NewEncoder(w).Encode(movie)
			return
		}
	}
}

func createMovies( w http.ResponseWriter , r * http.Request){
	w.Header().Set("Content-Type","application/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)   //movie will get the value of decoded content
	movie.ID = strconv.Itoa(rand.Intn(100000))
	movies = append(movies,movie)
	json.NewEncoder(w).Encode(movie)

}

func main(){
	r:=mux.NewRouter()

	movies = append(movies, Movie{ID: "1",Isbn: "438227",Title:"Movie one", Director: &Director{FirstName:"John",LastName:"Doe"}})
	movies =append(movies, Movie{ID: "2", Isbn: "2345325",Title:"Movie two",Director: &Director{FirstName:"Steve",LastName:"Jobs"}})

	r.HandleFunc("/movies",getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}",getMovie).Methods("GET")
	r.HandleFunc("/movies",createMovies).Methods("POST")
	r.HandleFunc("/movies/{id}",updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}",deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server at port 8000 \n")
	log.Fatal(http.ListenAndServe(":8000",r))
}

