# VideoSearchResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | YouTube video ID. | 
**Title** | **string** | Title of the YouTube video. | 
**Duration** | **int32** | Duration of the video in seconds. | 
**Uploaddate** | **string** | Date the video was uploaded (YYYY-MM-DD). | 
**Viewcount** | **int32** | Number of views for the video. | 
**Likecount** | **int32** | Number of likes for the video. Can be 0. | 
**Category** | **string** | YouTube category assigned to the video. | 
**Channelname** | **string** | Name of the YouTube channel that uploaded the video. | 
**Channelsubcount** | **int32** | Subscriber count of the channel at the time of data retrieval (may not be current). | 
**Channelcountryname** | **string** | Country associated with the channel (can be &#39;N/A&#39;). | 
**Channelthumbnailurl** | **string** | URL of the channel&#39;s thumbnail image. | 
**Channelid** | **string** | YouTube channel ID. | 
**Lang** | **string** | Language code (ISO 639-1) of the subtitles where the match was found. | 
**Hits** | [**[]SubtitleHit**](SubtitleHit.md) | List of subtitle segments matching the query within this video. | 

## Methods

### NewVideoSearchResult

`func NewVideoSearchResult(id string, title string, duration int32, uploaddate string, viewcount int32, likecount int32, category string, channelname string, channelsubcount int32, channelcountryname string, channelthumbnailurl string, channelid string, lang string, hits []SubtitleHit, ) *VideoSearchResult`

NewVideoSearchResult instantiates a new VideoSearchResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVideoSearchResultWithDefaults

`func NewVideoSearchResultWithDefaults() *VideoSearchResult`

NewVideoSearchResultWithDefaults instantiates a new VideoSearchResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *VideoSearchResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VideoSearchResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VideoSearchResult) SetId(v string)`

SetId sets Id field to given value.


### GetTitle

`func (o *VideoSearchResult) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *VideoSearchResult) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *VideoSearchResult) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetDuration

`func (o *VideoSearchResult) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *VideoSearchResult) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *VideoSearchResult) SetDuration(v int32)`

SetDuration sets Duration field to given value.


### GetUploaddate

`func (o *VideoSearchResult) GetUploaddate() string`

GetUploaddate returns the Uploaddate field if non-nil, zero value otherwise.

### GetUploaddateOk

`func (o *VideoSearchResult) GetUploaddateOk() (*string, bool)`

GetUploaddateOk returns a tuple with the Uploaddate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploaddate

`func (o *VideoSearchResult) SetUploaddate(v string)`

SetUploaddate sets Uploaddate field to given value.


### GetViewcount

`func (o *VideoSearchResult) GetViewcount() int32`

GetViewcount returns the Viewcount field if non-nil, zero value otherwise.

### GetViewcountOk

`func (o *VideoSearchResult) GetViewcountOk() (*int32, bool)`

GetViewcountOk returns a tuple with the Viewcount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewcount

`func (o *VideoSearchResult) SetViewcount(v int32)`

SetViewcount sets Viewcount field to given value.


### GetLikecount

`func (o *VideoSearchResult) GetLikecount() int32`

GetLikecount returns the Likecount field if non-nil, zero value otherwise.

### GetLikecountOk

`func (o *VideoSearchResult) GetLikecountOk() (*int32, bool)`

GetLikecountOk returns a tuple with the Likecount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLikecount

`func (o *VideoSearchResult) SetLikecount(v int32)`

SetLikecount sets Likecount field to given value.


### GetCategory

`func (o *VideoSearchResult) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *VideoSearchResult) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *VideoSearchResult) SetCategory(v string)`

SetCategory sets Category field to given value.


### GetChannelname

`func (o *VideoSearchResult) GetChannelname() string`

GetChannelname returns the Channelname field if non-nil, zero value otherwise.

### GetChannelnameOk

`func (o *VideoSearchResult) GetChannelnameOk() (*string, bool)`

GetChannelnameOk returns a tuple with the Channelname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelname

`func (o *VideoSearchResult) SetChannelname(v string)`

SetChannelname sets Channelname field to given value.


### GetChannelsubcount

`func (o *VideoSearchResult) GetChannelsubcount() int32`

GetChannelsubcount returns the Channelsubcount field if non-nil, zero value otherwise.

### GetChannelsubcountOk

`func (o *VideoSearchResult) GetChannelsubcountOk() (*int32, bool)`

GetChannelsubcountOk returns a tuple with the Channelsubcount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelsubcount

`func (o *VideoSearchResult) SetChannelsubcount(v int32)`

SetChannelsubcount sets Channelsubcount field to given value.


### GetChannelcountryname

`func (o *VideoSearchResult) GetChannelcountryname() string`

GetChannelcountryname returns the Channelcountryname field if non-nil, zero value otherwise.

### GetChannelcountrynameOk

`func (o *VideoSearchResult) GetChannelcountrynameOk() (*string, bool)`

GetChannelcountrynameOk returns a tuple with the Channelcountryname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelcountryname

`func (o *VideoSearchResult) SetChannelcountryname(v string)`

SetChannelcountryname sets Channelcountryname field to given value.


### GetChannelthumbnailurl

`func (o *VideoSearchResult) GetChannelthumbnailurl() string`

GetChannelthumbnailurl returns the Channelthumbnailurl field if non-nil, zero value otherwise.

### GetChannelthumbnailurlOk

`func (o *VideoSearchResult) GetChannelthumbnailurlOk() (*string, bool)`

GetChannelthumbnailurlOk returns a tuple with the Channelthumbnailurl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelthumbnailurl

`func (o *VideoSearchResult) SetChannelthumbnailurl(v string)`

SetChannelthumbnailurl sets Channelthumbnailurl field to given value.


### GetChannelid

`func (o *VideoSearchResult) GetChannelid() string`

GetChannelid returns the Channelid field if non-nil, zero value otherwise.

### GetChannelidOk

`func (o *VideoSearchResult) GetChannelidOk() (*string, bool)`

GetChannelidOk returns a tuple with the Channelid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelid

`func (o *VideoSearchResult) SetChannelid(v string)`

SetChannelid sets Channelid field to given value.


### GetLang

`func (o *VideoSearchResult) GetLang() string`

GetLang returns the Lang field if non-nil, zero value otherwise.

### GetLangOk

`func (o *VideoSearchResult) GetLangOk() (*string, bool)`

GetLangOk returns a tuple with the Lang field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLang

`func (o *VideoSearchResult) SetLang(v string)`

SetLang sets Lang field to given value.


### GetHits

`func (o *VideoSearchResult) GetHits() []SubtitleHit`

GetHits returns the Hits field if non-nil, zero value otherwise.

### GetHitsOk

`func (o *VideoSearchResult) GetHitsOk() (*[]SubtitleHit, bool)`

GetHitsOk returns a tuple with the Hits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHits

`func (o *VideoSearchResult) SetHits(v []SubtitleHit)`

SetHits sets Hits field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


