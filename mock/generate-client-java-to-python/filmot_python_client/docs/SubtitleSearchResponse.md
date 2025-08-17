# SubtitleSearchResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**totalresultcount** | **int** | The total number of video results found matching the query criteria across all pages. | 
**result** | [**List[VideoSearchResult]**](VideoSearchResult.md) | An array of video search results for the current page. | 

## Example

```python
from openapi_client.models.subtitle_search_response import SubtitleSearchResponse

# TODO update the JSON string below
json = "{}"
# create an instance of SubtitleSearchResponse from a JSON string
subtitle_search_response_instance = SubtitleSearchResponse.from_json(json)
# print the JSON string representation of the object
print(SubtitleSearchResponse.to_json())

# convert the object into a dict
subtitle_search_response_dict = subtitle_search_response_instance.to_dict()
# create an instance of SubtitleSearchResponse from a dict
subtitle_search_response_from_dict = SubtitleSearchResponse.from_dict(subtitle_search_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


