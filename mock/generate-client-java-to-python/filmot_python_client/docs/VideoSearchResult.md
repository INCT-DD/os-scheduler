# VideoSearchResult


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **str** | YouTube video ID. | 
**title** | **str** | Title of the YouTube video. | 
**duration** | **int** | Duration of the video in seconds. | 
**uploaddate** | **date** | Date the video was uploaded (YYYY-MM-DD). | 
**viewcount** | **int** | Number of views for the video. | 
**likecount** | **int** | Number of likes for the video. Can be 0. | 
**category** | **str** | YouTube category assigned to the video. | 
**channelname** | **str** | Name of the YouTube channel that uploaded the video. | 
**channelsubcount** | **int** | Subscriber count of the channel at the time of data retrieval (may not be current). | 
**channelcountryname** | **str** | Country associated with the channel (can be &#39;N/A&#39;). | 
**channelthumbnailurl** | **str** | URL of the channel&#39;s thumbnail image. | 
**channelid** | **str** | YouTube channel ID. | 
**lang** | **str** | Language code (ISO 639-1) of the subtitles where the match was found. | 
**hits** | [**List[SubtitleHit]**](SubtitleHit.md) | List of subtitle segments matching the query within this video. | 

## Example

```python
from openapi_client.models.video_search_result import VideoSearchResult

# TODO update the JSON string below
json = "{}"
# create an instance of VideoSearchResult from a JSON string
video_search_result_instance = VideoSearchResult.from_json(json)
# print the JSON string representation of the object
print(VideoSearchResult.to_json())

# convert the object into a dict
video_search_result_dict = video_search_result_instance.to_dict()
# create an instance of VideoSearchResult from a dict
video_search_result_from_dict = VideoSearchResult.from_dict(video_search_result_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


