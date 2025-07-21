package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	openapiclient "{CLIENT_NAME}/go_client"
)

func GetSearchSubtitles() {
	// Initiate query params configured in spec.yaml
	// These values shoud be passed from the worker in Go exec command
	var query string
	var channel string
	var channelCount int32
	var queryVideoID string
	var lang string
	var page int32
	var category string
	var excludeCategory string
	var license int32
	var maxViews int32
	var minViews int32
	var maxLikes int32
	var minLikes int32
	var country int32
	var channelID string
	var title string
	var startDuration int32
	var endDuration int32
	var searchManualSubs int32
	var startDate string
	var endDate string

	// Start configuration with Headers set in Spec
	// Values are passed from user in Create Spec endpoint and saved in MongoDB
	configuration := openapiclient.NewConfiguration()

	// Add each Header with its corresponding value
	configuration.AddDefaultHeader("{HEADER_KEY}", "{HEADER_VALUE}")
	// ...

	// Create API Client and use it to call the function needed
	apiClient := openapiclient.NewAPIClient(configuration)

	// Call the function and each one of the query params with their values
	_, r, err := apiClient.SubtitleSearchAPI.GetsearchsubtitlesGet(context.Background()).
		Query(query).
		Channel(channel).
		ChannelCount(channelCount).
		QueryVideoID(queryVideoID).
		Lang(lang).
		Page(page).
		Category(category).
		ExcludeCategory(excludeCategory).
		License(license).
		MaxViews(maxViews).
		MinViews(minViews).
		MaxLikes(maxLikes).
		MinLikes(minLikes).
		Country(country).
		ChannelID(channelID).
		Title(title).
		StartDuration(startDuration).
		EndDuration(endDuration).
		SearchManualSubs(searchManualSubs).
		StartDate(startDate).
		EndDate(endDate).
		Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error when calling `SubtitleSearchAPI.GetsearchsubtitlesGet``: %v", err)
		fmt.Fprintln(os.Stderr, "Full HTTP response: %v", r)
		os.Exit(1)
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

	fmt.Printf(data)
}
