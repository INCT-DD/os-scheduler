# SubtitleHit

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int32** | Index of the hit within the video&#39;s hits array. | 
**Start** | **float32** | Start time of the subtitle match in seconds. | 
**Dur** | **float32** | Duration of the subtitle match in seconds. | 
**Token** | **string** | The matched subtitle text segment. | 
**TokenLen** | **int32** | Length of the matched token string. | 
**CtxBefore** | **string** | Subtitle text context immediately preceding the matched token. | 
**CtxAfter** | **string** | Subtitle text context immediately following the matched token. | 
**Break** | **int32** | Flag indicating a break or specific condition related to the hit (exact meaning unclear from example, likely 0 or 1). | 

## Methods

### NewSubtitleHit

`func NewSubtitleHit(id int32, start float32, dur float32, token string, tokenLen int32, ctxBefore string, ctxAfter string, break_ int32, ) *SubtitleHit`

NewSubtitleHit instantiates a new SubtitleHit object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubtitleHitWithDefaults

`func NewSubtitleHitWithDefaults() *SubtitleHit`

NewSubtitleHitWithDefaults instantiates a new SubtitleHit object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SubtitleHit) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SubtitleHit) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SubtitleHit) SetId(v int32)`

SetId sets Id field to given value.


### GetStart

`func (o *SubtitleHit) GetStart() float32`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *SubtitleHit) GetStartOk() (*float32, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *SubtitleHit) SetStart(v float32)`

SetStart sets Start field to given value.


### GetDur

`func (o *SubtitleHit) GetDur() float32`

GetDur returns the Dur field if non-nil, zero value otherwise.

### GetDurOk

`func (o *SubtitleHit) GetDurOk() (*float32, bool)`

GetDurOk returns a tuple with the Dur field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDur

`func (o *SubtitleHit) SetDur(v float32)`

SetDur sets Dur field to given value.


### GetToken

`func (o *SubtitleHit) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *SubtitleHit) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *SubtitleHit) SetToken(v string)`

SetToken sets Token field to given value.


### GetTokenLen

`func (o *SubtitleHit) GetTokenLen() int32`

GetTokenLen returns the TokenLen field if non-nil, zero value otherwise.

### GetTokenLenOk

`func (o *SubtitleHit) GetTokenLenOk() (*int32, bool)`

GetTokenLenOk returns a tuple with the TokenLen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLen

`func (o *SubtitleHit) SetTokenLen(v int32)`

SetTokenLen sets TokenLen field to given value.


### GetCtxBefore

`func (o *SubtitleHit) GetCtxBefore() string`

GetCtxBefore returns the CtxBefore field if non-nil, zero value otherwise.

### GetCtxBeforeOk

`func (o *SubtitleHit) GetCtxBeforeOk() (*string, bool)`

GetCtxBeforeOk returns a tuple with the CtxBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCtxBefore

`func (o *SubtitleHit) SetCtxBefore(v string)`

SetCtxBefore sets CtxBefore field to given value.


### GetCtxAfter

`func (o *SubtitleHit) GetCtxAfter() string`

GetCtxAfter returns the CtxAfter field if non-nil, zero value otherwise.

### GetCtxAfterOk

`func (o *SubtitleHit) GetCtxAfterOk() (*string, bool)`

GetCtxAfterOk returns a tuple with the CtxAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCtxAfter

`func (o *SubtitleHit) SetCtxAfter(v string)`

SetCtxAfter sets CtxAfter field to given value.


### GetBreak

`func (o *SubtitleHit) GetBreak() int32`

GetBreak returns the Break field if non-nil, zero value otherwise.

### GetBreakOk

`func (o *SubtitleHit) GetBreakOk() (*int32, bool)`

GetBreakOk returns a tuple with the Break field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBreak

`func (o *SubtitleHit) SetBreak(v int32)`

SetBreak sets Break field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


