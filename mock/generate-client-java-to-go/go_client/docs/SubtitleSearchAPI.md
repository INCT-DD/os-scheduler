# \SubtitleSearchAPI

All URIs are relative to *https://filmot-tube-metadata-archive.p.rapidapi.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetsearchsubtitlesGet**](SubtitleSearchAPI.md#GetsearchsubtitlesGet) | **Get** /getsearchsubtitles | Find YouTube Videos by Subtitles



## GetsearchsubtitlesGet

> SubtitleSearchResponse GetsearchsubtitlesGet(ctx).Query(query).Channel(channel).ChannelCount(channelCount).QueryVideoID(queryVideoID).Lang(lang).Page(page).Category(category).ExcludeCategory(excludeCategory).License(license).MaxViews(maxViews).MinViews(minViews).MaxLikes(maxLikes).MinLikes(minLikes).Country(country).ChannelID(channelID).Title(title).StartDuration(startDuration).EndDuration(endDuration).SearchManualSubs(searchManualSubs).StartDate(startDate).EndDate(endDate).Execute()

Find YouTube Videos by Subtitles



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	query := "hello world" // string | The text to search for in the subtitle data. Phrases can be enclosed in double quotation marks.
	channel := "Technology Explained" // string | Used to find the top N YouTube channels that best match the specified text. The search then proceeds using only these selected channels. (optional)
	channelCount := int32(5) // int32 | Limits the number (N) of top channels to consider when the 'channel' parameter is specified. (optional) (default to 10)
	queryVideoID := "dQw4w9WgXcQ" // string | Use with a specific video ID from the 'more_results' array of a previous search to get hit and subtitle data for that specific video instead of the default first result. (optional)
	lang := "en" // string | A two-letter language code (ISO 639-1) to limit the search to subtitles in that specific language. List is not exhaustive. (optional)
	page := int32(2) // int32 | Specifies the page number for results. Each page contains at most 50 results. (optional) (default to 1)
	category := "Science & Technology" // string | Filters results to include only videos matching the exact category string provided. (optional)
	excludeCategory := "Music,Gaming" // string | A comma-delimited list of categories to exclude from the search results. (optional)
	license := int32(2) // int32 | Filters videos by license type. 1 for Standard YouTube License, 2 for Creative Commons License. (optional) (default to 2)
	maxViews := int32(50000) // int32 | Filters videos to include only those with views up to this maximum number. (optional) (default to 100000)
	minViews := int32(5000) // int32 | Filters videos to include only those with views equal to or greater than this minimum number. (optional) (default to 1000)
	maxLikes := int32(2000) // int32 | Filters videos to include only those with likes up to this maximum number. (optional) (default to 100000)
	minLikes := int32(100) // int32 | Filters videos to include only those with likes equal to or greater than this minimum number. (optional) (default to 1000)
	country := int32(217) // int32 | Filters videos based on the country code specified by the channel owner (can be unreliable). Requires an integer representing the country code (see main description for mapping). (optional) (default to 153)
	channelID := "UCBJycsmduvYEL83R_U4JriQ" // string | Limits the search to a specific YouTube channel ID. (optional)
	title := "Tutorial" // string | Filters results based on a query matching the video title. (optional)
	startDuration := int32(300) // int32 | Filters videos to include only those with a minimal duration (in seconds) equal to or greater than this value. (optional) (default to 60)
	endDuration := int32(600) // int32 | Filters videos to include only those with a maximal duration (in seconds) equal to or less than this value. (optional) (default to 3600)
	searchManualSubs := int32(1) // int32 | Set to 1 to search within manually created subtitles. By default (or if omitted/set to 0), the search uses automatically generated subtitles. (optional) (default to 1)
	startDate := time.Now() // string | Filters videos to include only those published on or after this date (YYYY-MM-DD). (optional)
	endDate := time.Now() // string | Filters videos to include only those published on or before this date (YYYY-MM-DD). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SubtitleSearchAPI.GetsearchsubtitlesGet(context.Background()).Query(query).Channel(channel).ChannelCount(channelCount).QueryVideoID(queryVideoID).Lang(lang).Page(page).Category(category).ExcludeCategory(excludeCategory).License(license).MaxViews(maxViews).MinViews(minViews).MaxLikes(maxLikes).MinLikes(minLikes).Country(country).ChannelID(channelID).Title(title).StartDuration(startDuration).EndDuration(endDuration).SearchManualSubs(searchManualSubs).StartDate(startDate).EndDate(endDate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SubtitleSearchAPI.GetsearchsubtitlesGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetsearchsubtitlesGet`: SubtitleSearchResponse
	fmt.Fprintf(os.Stdout, "Response from `SubtitleSearchAPI.GetsearchsubtitlesGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetsearchsubtitlesGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **query** | **string** | The text to search for in the subtitle data. Phrases can be enclosed in double quotation marks. | 
 **channel** | **string** | Used to find the top N YouTube channels that best match the specified text. The search then proceeds using only these selected channels. | 
 **channelCount** | **int32** | Limits the number (N) of top channels to consider when the &#39;channel&#39; parameter is specified. | [default to 10]
 **queryVideoID** | **string** | Use with a specific video ID from the &#39;more_results&#39; array of a previous search to get hit and subtitle data for that specific video instead of the default first result. | 
 **lang** | **string** | A two-letter language code (ISO 639-1) to limit the search to subtitles in that specific language. List is not exhaustive. | 
 **page** | **int32** | Specifies the page number for results. Each page contains at most 50 results. | [default to 1]
 **category** | **string** | Filters results to include only videos matching the exact category string provided. | 
 **excludeCategory** | **string** | A comma-delimited list of categories to exclude from the search results. | 
 **license** | **int32** | Filters videos by license type. 1 for Standard YouTube License, 2 for Creative Commons License. | [default to 2]
 **maxViews** | **int32** | Filters videos to include only those with views up to this maximum number. | [default to 100000]
 **minViews** | **int32** | Filters videos to include only those with views equal to or greater than this minimum number. | [default to 1000]
 **maxLikes** | **int32** | Filters videos to include only those with likes up to this maximum number. | [default to 100000]
 **minLikes** | **int32** | Filters videos to include only those with likes equal to or greater than this minimum number. | [default to 1000]
 **country** | **int32** | Filters videos based on the country code specified by the channel owner (can be unreliable). Requires an integer representing the country code (see main description for mapping). | [default to 153]
 **channelID** | **string** | Limits the search to a specific YouTube channel ID. | 
 **title** | **string** | Filters results based on a query matching the video title. | 
 **startDuration** | **int32** | Filters videos to include only those with a minimal duration (in seconds) equal to or greater than this value. | [default to 60]
 **endDuration** | **int32** | Filters videos to include only those with a maximal duration (in seconds) equal to or less than this value. | [default to 3600]
 **searchManualSubs** | **int32** | Set to 1 to search within manually created subtitles. By default (or if omitted/set to 0), the search uses automatically generated subtitles. | [default to 1]
 **startDate** | **string** | Filters videos to include only those published on or after this date (YYYY-MM-DD). | 
 **endDate** | **string** | Filters videos to include only those published on or before this date (YYYY-MM-DD). | 

### Return type

[**SubtitleSearchResponse**](SubtitleSearchResponse.md)

### Authorization

[rapidApiKey](../README.md#rapidApiKey), [rapidApiHost](../README.md#rapidApiHost)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

