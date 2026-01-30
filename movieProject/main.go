package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

var movies []Movie

var movieCache map[string]Movie

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

func getMovieById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id := params["id"]

	if _, ok := movieCache[id]; !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode("Movie Not Found")
		return
	}

	json.NewEncoder(w).Encode(movieCache[id])
}

func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var movie Movie
	json.NewDecoder(r.Body).Decode(&movie)

	if _, ok := movieCache[movie.ID]; ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Movie ID already exists")
		return
	}

	movieCache[movie.ID] = movie
	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movies)
}

func updateMovieById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id := params["id"]

	var movie Movie
	json.NewDecoder(r.Body).Decode(&movie)

	if _, ok := movieCache[id]; !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Movie ID does not exists")
		return
	}

	for index, item := range movies {
		if item.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			movie.ID = params["id"]
			movies = append(movies, movie)
			json.NewEncoder(w).Encode(movie)
			return
		}
	}

}

func deleteMovieById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	if _, ok := movieCache[params["id"]]; !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Movie ID does not exists")
		return
	}

	for index, item := range movies {
		if item.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}

	json.NewEncoder(w).Encode(movies)
}

func main() {
	r := mux.NewRouter()

	movieCache = make(map[string]Movie)

	movies = append(movies, Movie{
		ID: "1", Isbn: "221122", Title: "First Movie", Director: &Director{
			FirstName: "Prashant", LastName: "Neel",
		},
	})

	for _, movie := range movies {
		if _, ok := movieCache[movie.ID]; !ok {
			movieCache[movie.ID] = movie
		}
	}

	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovieById).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovieById).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovieById).Methods("DELETE")

	fmt.Println("Server starting at 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
