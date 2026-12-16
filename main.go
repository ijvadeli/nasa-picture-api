package main

import (
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
)

type Response struct {
	Date     string `json:"date"`
	Title    string `json:"title"`
	URL      string `json:"hdurl"`
	Original string `json:"url"`
}

func main() {
	// Where to get data from
	resp, err := http.Get("https://science.nasa.gov/wp-json/wp/v2/apod-basic")
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	// Read body response data
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	// Create images slice from Response struct
	var images []Response

	if err := json.Unmarshal(data, &images); err != nil {
		log.Fatal(err)
	}

	// Writing to the template file
	var tmplFile = "images.tmpl"
	tmpl, err := template.New(tmplFile).ParseFiles(tmplFile)
	if err != nil {
		log.Fatal(err)
	}

	// Web server router
	r := http.NewServeMux()

	// Router handlerfunc for home to display images.tmpl content
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		err := tmpl.Execute(w, images)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Println("Running at http://localhost:8080")
	// Listen and serve on port 8080
	log.Fatal(http.ListenAndServe(":8080", r))
}
