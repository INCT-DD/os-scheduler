# SubtitleSearchResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Totalresultcount** | **int32** | The total number of video results found matching the query criteria across all pages. | 
**Result** | [**[]VideoSearchResult**](VideoSearchResult.md) | An array of video search results for the current page. | 

## Methods

### NewSubtitleSearchResponse

`func NewSubtitleSearchResponse(totalresultcount int32, result []VideoSearchResult, ) *SubtitleSearchResponse`

NewSubtitleSearchResponse instantiates a new SubtitleSearchResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubtitleSearchResponseWithDefaults

`func NewSubtitleSearchResponseWithDefaults() *SubtitleSearchResponse`

NewSubtitleSearchResponseWithDefaults instantiates a new SubtitleSearchResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalresultcount

`func (o *SubtitleSearchResponse) GetTotalresultcount() int32`

GetTotalresultcount returns the Totalresultcount field if non-nil, zero value otherwise.

### GetTotalresultcountOk

`func (o *SubtitleSearchResponse) GetTotalresultcountOk() (*int32, bool)`

GetTotalresultcountOk returns a tuple with the Totalresultcount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalresultcount

`func (o *SubtitleSearchResponse) SetTotalresultcount(v int32)`

SetTotalresultcount sets Totalresultcount field to given value.


### GetResult

`func (o *SubtitleSearchResponse) GetResult() []VideoSearchResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *SubtitleSearchResponse) GetResultOk() (*[]VideoSearchResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *SubtitleSearchResponse) SetResult(v []VideoSearchResult)`

SetResult sets Result field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


