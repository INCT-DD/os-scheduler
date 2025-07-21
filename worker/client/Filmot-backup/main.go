package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	openapiclient "Filmot/go_client"
)

func main() {
	// Initiate query params configured in spec.yaml
	// These values shoud be passed from the worker in Go exec command
	var term string = "Science Channel"

	// Start configuration with Headers set in Spec
	// Values are passed from user in Create Spec endpoint and saved in MongoDB
	configuration := openapiclient.NewConfiguration()

	// Add each Header with its corresponding value
	configuration.AddDefaultHeader("x-rapidapi-host", "filmot-tube-metadata-archive.p.rapidapi.com")
	configuration.AddDefaultHeader("x-rapidapi-key", "THEi6IKsE3mshLA9rbwj6DMQLAI1p1BHU0qjsn1xqbzwX5ArMB")
	// ...

	// Create API Client and use it to call the function needed
	apiClient := openapiclient.NewAPIClient(configuration)

	// Call the function and each one of the query params with their values
	_, r, err := apiClient.ChannelSearchAPI.GetsearchchannelsGet(context.Background()).
		Term(term).
		Execute()
	if err != nil {
		if err.Error() != "undefined response type" && (r.StatusCode < 200 || r.StatusCode >= 300) {
			fmt.Fprintln(os.Stderr, "Error when calling `ChannelSearchAPI.GetsearchchannelsGet``: %v", err)
			fmt.Fprintln(os.Stderr, "Full HTTP response: %v", r)
			os.Exit(1)
		}
	}

	bodyRes, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error io.ReadAll: %v", err)
		os.Exit(1)
	}

	var data interface{}
	err = json.Unmarshal([]byte(bodyRes), &data)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error json.Unmarshal: %v", err)
		os.Exit(1)
	}

	fmt.Print(data)
}
