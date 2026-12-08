package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	// Where to get data from
	resp, err := http.Get("https://science.nasa.gov/wp-json/wp/v2/apod-basic")
	if err != nil {
		panic(err)
	}

	// Read body response data
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(respData))
}
