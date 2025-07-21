# \ChannelSearchAPI

All URIs are relative to *https://filmot-tube-metadata-archive.p.rapidapi.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetsearchchannelsGet**](ChannelSearchAPI.md#GetsearchchannelsGet) | **Get** /getsearchchannels | Find YouTube Channels



## GetsearchchannelsGet

> []ChannelSearchResult GetsearchchannelsGet(ctx).Term(term).Execute()

Find YouTube Channels



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	term := "Science Channel" // string | Query to filter by the channel name or handle.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ChannelSearchAPI.GetsearchchannelsGet(context.Background()).Term(term).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ChannelSearchAPI.GetsearchchannelsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetsearchchannelsGet`: []ChannelSearchResult
	fmt.Fprintf(os.Stdout, "Response from `ChannelSearchAPI.GetsearchchannelsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetsearchchannelsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **term** | **string** | Query to filter by the channel name or handle. | 

### Return type

[**[]ChannelSearchResult**](ChannelSearchResult.md)

### Authorization

[rapidApiKey](../README.md#rapidApiKey), [rapidApiHost](../README.md#rapidApiHost)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

