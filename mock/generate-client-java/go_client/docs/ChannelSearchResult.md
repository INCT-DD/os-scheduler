# ChannelSearchResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**R** | **int32** | Rank or relevance score (exact meaning unclear). | 
**Value** | **string** | The YouTube channel ID. | 
**Label** | **string** | The display name of the YouTube channel. | 
**Thumbnailurl** | **string** | URL of the channel&#39;s thumbnail image. | 
**Subcount** | **int32** | Raw subscriber count for the channel. | 
**Subcountp** | **string** | Formatted subscriber count string (e.g., \&quot;522\&quot;, \&quot;5.2K\&quot;, \&quot;1M\&quot;). | 
**Viewcount** | **int32** | Raw view count for the channel. | 
**Viewcountp** | **string** | Formatted view count string (e.g., \&quot;132.9K\&quot;). | 
**Newshortname** | **string** | The channel&#39;s handle (usually starts with &#39;@&#39;). | 
**Islist** | **bool** | Boolean flag, purpose unclear from the example. | 

## Methods

### NewChannelSearchResult

`func NewChannelSearchResult(r int32, value string, label string, thumbnailurl string, subcount int32, subcountp string, viewcount int32, viewcountp string, newshortname string, islist bool, ) *ChannelSearchResult`

NewChannelSearchResult instantiates a new ChannelSearchResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChannelSearchResultWithDefaults

`func NewChannelSearchResultWithDefaults() *ChannelSearchResult`

NewChannelSearchResultWithDefaults instantiates a new ChannelSearchResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetR

`func (o *ChannelSearchResult) GetR() int32`

GetR returns the R field if non-nil, zero value otherwise.

### GetROk

`func (o *ChannelSearchResult) GetROk() (*int32, bool)`

GetROk returns a tuple with the R field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetR

`func (o *ChannelSearchResult) SetR(v int32)`

SetR sets R field to given value.


### GetValue

`func (o *ChannelSearchResult) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ChannelSearchResult) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ChannelSearchResult) SetValue(v string)`

SetValue sets Value field to given value.


### GetLabel

`func (o *ChannelSearchResult) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *ChannelSearchResult) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *ChannelSearchResult) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetThumbnailurl

`func (o *ChannelSearchResult) GetThumbnailurl() string`

GetThumbnailurl returns the Thumbnailurl field if non-nil, zero value otherwise.

### GetThumbnailurlOk

`func (o *ChannelSearchResult) GetThumbnailurlOk() (*string, bool)`

GetThumbnailurlOk returns a tuple with the Thumbnailurl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbnailurl

`func (o *ChannelSearchResult) SetThumbnailurl(v string)`

SetThumbnailurl sets Thumbnailurl field to given value.


### GetSubcount

`func (o *ChannelSearchResult) GetSubcount() int32`

GetSubcount returns the Subcount field if non-nil, zero value otherwise.

### GetSubcountOk

`func (o *ChannelSearchResult) GetSubcountOk() (*int32, bool)`

GetSubcountOk returns a tuple with the Subcount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubcount

`func (o *ChannelSearchResult) SetSubcount(v int32)`

SetSubcount sets Subcount field to given value.


### GetSubcountp

`func (o *ChannelSearchResult) GetSubcountp() string`

GetSubcountp returns the Subcountp field if non-nil, zero value otherwise.

### GetSubcountpOk

`func (o *ChannelSearchResult) GetSubcountpOk() (*string, bool)`

GetSubcountpOk returns a tuple with the Subcountp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubcountp

`func (o *ChannelSearchResult) SetSubcountp(v string)`

SetSubcountp sets Subcountp field to given value.


### GetViewcount

`func (o *ChannelSearchResult) GetViewcount() int32`

GetViewcount returns the Viewcount field if non-nil, zero value otherwise.

### GetViewcountOk

`func (o *ChannelSearchResult) GetViewcountOk() (*int32, bool)`

GetViewcountOk returns a tuple with the Viewcount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewcount

`func (o *ChannelSearchResult) SetViewcount(v int32)`

SetViewcount sets Viewcount field to given value.


### GetViewcountp

`func (o *ChannelSearchResult) GetViewcountp() string`

GetViewcountp returns the Viewcountp field if non-nil, zero value otherwise.

### GetViewcountpOk

`func (o *ChannelSearchResult) GetViewcountpOk() (*string, bool)`

GetViewcountpOk returns a tuple with the Viewcountp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewcountp

`func (o *ChannelSearchResult) SetViewcountp(v string)`

SetViewcountp sets Viewcountp field to given value.


### GetNewshortname

`func (o *ChannelSearchResult) GetNewshortname() string`

GetNewshortname returns the Newshortname field if non-nil, zero value otherwise.

### GetNewshortnameOk

`func (o *ChannelSearchResult) GetNewshortnameOk() (*string, bool)`

GetNewshortnameOk returns a tuple with the Newshortname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewshortname

`func (o *ChannelSearchResult) SetNewshortname(v string)`

SetNewshortname sets Newshortname field to given value.


### GetIslist

`func (o *ChannelSearchResult) GetIslist() bool`

GetIslist returns the Islist field if non-nil, zero value otherwise.

### GetIslistOk

`func (o *ChannelSearchResult) GetIslistOk() (*bool, bool)`

GetIslistOk returns a tuple with the Islist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIslist

`func (o *ChannelSearchResult) SetIslist(v bool)`

SetIslist sets Islist field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


