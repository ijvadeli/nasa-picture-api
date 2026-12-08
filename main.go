package main

import (
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
)

type Response struct {
	Date  string `json:"date"`
	Title string `json:"title"`
	URL   string `json:"hdurl"`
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

	err = tmpl.Execute(os.Stdout, images)
	if err != nil {
		log.Fatal(err)
	}
}
