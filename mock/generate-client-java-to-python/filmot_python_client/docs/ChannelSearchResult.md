# ChannelSearchResult

Represents a single channel found in the search results.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**r** | **int** | Rank or relevance score (exact meaning unclear). | 
**value** | **str** | The YouTube channel ID. | 
**label** | **str** | The display name of the YouTube channel. | 
**thumbnailurl** | **str** | URL of the channel&#39;s thumbnail image. | 
**subcount** | **int** | Raw subscriber count for the channel. | 
**subcountp** | **str** | Formatted subscriber count string (e.g., \&quot;522\&quot;, \&quot;5.2K\&quot;, \&quot;1M\&quot;). | 
**viewcount** | **int** | Raw view count for the channel. | 
**viewcountp** | **str** | Formatted view count string (e.g., \&quot;132.9K\&quot;). | 
**newshortname** | **str** | The channel&#39;s handle (usually starts with &#39;@&#39;). | 
**islist** | **bool** | Boolean flag, purpose unclear from the example. | 

## Example

```python
from openapi_client.models.channel_search_result import ChannelSearchResult

# TODO update the JSON string below
json = "{}"
# create an instance of ChannelSearchResult from a JSON string
channel_search_result_instance = ChannelSearchResult.from_json(json)
# print the JSON string representation of the object
print(ChannelSearchResult.to_json())

# convert the object into a dict
channel_search_result_dict = channel_search_result_instance.to_dict()
# create an instance of ChannelSearchResult from a dict
channel_search_result_from_dict = ChannelSearchResult.from_dict(channel_search_result_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


