# SubtitleHit


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** | Index of the hit within the video&#39;s hits array. | 
**start** | **float** | Start time of the subtitle match in seconds. | 
**dur** | **float** | Duration of the subtitle match in seconds. | 
**token** | **str** | The matched subtitle text segment. | 
**token_len** | **int** | Length of the matched token string. | 
**ctx_before** | **str** | Subtitle text context immediately preceding the matched token. | 
**ctx_after** | **str** | Subtitle text context immediately following the matched token. | 
**var_break** | **int** | Flag indicating a break or specific condition related to the hit (exact meaning unclear from example, likely 0 or 1). | 

## Example

```python
from openapi_client.models.subtitle_hit import SubtitleHit

# TODO update the JSON string below
json = "{}"
# create an instance of SubtitleHit from a JSON string
subtitle_hit_instance = SubtitleHit.from_json(json)
# print the JSON string representation of the object
print(SubtitleHit.to_json())

# convert the object into a dict
subtitle_hit_dict = subtitle_hit_instance.to_dict()
# create an instance of SubtitleHit from a dict
subtitle_hit_from_dict = SubtitleHit.from_dict(subtitle_hit_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


