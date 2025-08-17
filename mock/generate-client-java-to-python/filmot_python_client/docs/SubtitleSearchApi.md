# openapi_client.SubtitleSearchApi

All URIs are relative to *https://filmot-tube-metadata-archive.p.rapidapi.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**getsearchsubtitles_get**](SubtitleSearchApi.md#getsearchsubtitles_get) | **GET** /getsearchsubtitles | Find YouTube Videos by Subtitles


# **getsearchsubtitles_get**
> SubtitleSearchResponse getsearchsubtitles_get(query, channel=channel, channel_count=channel_count, query_video_id=query_video_id, lang=lang, page=page, category=category, exclude_category=exclude_category, license=license, max_views=max_views, min_views=min_views, max_likes=max_likes, min_likes=min_likes, country=country, channel_id=channel_id, title=title, start_duration=start_duration, end_duration=end_duration, search_manual_subs=search_manual_subs, start_date=start_date, end_date=end_date)

Find YouTube Videos by Subtitles

Searches for YouTube videos based on the content of their subtitles and other optional parameters. The request body must be empty.

### Example

* Api Key Authentication (rapidApiKey):
* Api Key Authentication (rapidApiHost):

```python
import openapi_client
from openapi_client.models.subtitle_search_response import SubtitleSearchResponse
from openapi_client.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://filmot-tube-metadata-archive.p.rapidapi.com
# See configuration.py for a list of all supported configuration parameters.
configuration = openapi_client.Configuration(
    host = "https://filmot-tube-metadata-archive.p.rapidapi.com"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

# Configure API key authorization: rapidApiKey
configuration.api_key['rapidApiKey'] = os.environ["API_KEY"]

# Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
# configuration.api_key_prefix['rapidApiKey'] = 'Bearer'

# Configure API key authorization: rapidApiHost
configuration.api_key['rapidApiHost'] = os.environ["API_KEY"]

# Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
# configuration.api_key_prefix['rapidApiHost'] = 'Bearer'

# Enter a context with an instance of the API client
with openapi_client.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = openapi_client.SubtitleSearchApi(api_client)
    query = 'hello world' # str | The text to search for in the subtitle data. Phrases can be enclosed in double quotation marks.
    channel = 'Technology Explained' # str | Used to find the top N YouTube channels that best match the specified text. The search then proceeds using only these selected channels. (optional)
    channel_count = 10 # int | Limits the number (N) of top channels to consider when the 'channel' parameter is specified. (optional) (default to 10)
    query_video_id = 'dQw4w9WgXcQ' # str | Use with a specific video ID from the 'more_results' array of a previous search to get hit and subtitle data for that specific video instead of the default first result. (optional)
    lang = 'en' # str | A two-letter language code (ISO 639-1) to limit the search to subtitles in that specific language. List is not exhaustive. (optional)
    page = 1 # int | Specifies the page number for results. Each page contains at most 50 results. (optional) (default to 1)
    category = 'Science & Technology' # str | Filters results to include only videos matching the exact category string provided. (optional)
    exclude_category = 'Music,Gaming' # str | A comma-delimited list of categories to exclude from the search results. (optional)
    license = 2 # int | Filters videos by license type. 1 for Standard YouTube License, 2 for Creative Commons License. (optional) (default to 2)
    max_views = 100000 # int | Filters videos to include only those with views up to this maximum number. (optional) (default to 100000)
    min_views = 1000 # int | Filters videos to include only those with views equal to or greater than this minimum number. (optional) (default to 1000)
    max_likes = 100000 # int | Filters videos to include only those with likes up to this maximum number. (optional) (default to 100000)
    min_likes = 1000 # int | Filters videos to include only those with likes equal to or greater than this minimum number. (optional) (default to 1000)
    country = 153 # int | Filters videos based on the country code specified by the channel owner (can be unreliable). Requires an integer representing the country code (see main description for mapping). (optional) (default to 153)
    channel_id = 'UCBJycsmduvYEL83R_U4JriQ' # str | Limits the search to a specific YouTube channel ID. (optional)
    title = 'Tutorial' # str | Filters results based on a query matching the video title. (optional)
    start_duration = 60 # int | Filters videos to include only those with a minimal duration (in seconds) equal to or greater than this value. (optional) (default to 60)
    end_duration = 3600 # int | Filters videos to include only those with a maximal duration (in seconds) equal to or less than this value. (optional) (default to 3600)
    search_manual_subs = 1 # int | Set to 1 to search within manually created subtitles. By default (or if omitted/set to 0), the search uses automatically generated subtitles. (optional) (default to 1)
    start_date = 'Sat Dec 31 21:00:00 GMT-03:00 2022' # date | Filters videos to include only those published on or after this date (YYYY-MM-DD). (optional)
    end_date = 'Sat Dec 30 21:00:00 GMT-03:00 2023' # date | Filters videos to include only those published on or before this date (YYYY-MM-DD). (optional)

    try:
        # Find YouTube Videos by Subtitles
        api_response = api_instance.getsearchsubtitles_get(query, channel=channel, channel_count=channel_count, query_video_id=query_video_id, lang=lang, page=page, category=category, exclude_category=exclude_category, license=license, max_views=max_views, min_views=min_views, max_likes=max_likes, min_likes=min_likes, country=country, channel_id=channel_id, title=title, start_duration=start_duration, end_duration=end_duration, search_manual_subs=search_manual_subs, start_date=start_date, end_date=end_date)
        print("The response of SubtitleSearchApi->getsearchsubtitles_get:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling SubtitleSearchApi->getsearchsubtitles_get: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **query** | **str**| The text to search for in the subtitle data. Phrases can be enclosed in double quotation marks. | 
 **channel** | **str**| Used to find the top N YouTube channels that best match the specified text. The search then proceeds using only these selected channels. | [optional] 
 **channel_count** | **int**| Limits the number (N) of top channels to consider when the &#39;channel&#39; parameter is specified. | [optional] [default to 10]
 **query_video_id** | **str**| Use with a specific video ID from the &#39;more_results&#39; array of a previous search to get hit and subtitle data for that specific video instead of the default first result. | [optional] 
 **lang** | **str**| A two-letter language code (ISO 639-1) to limit the search to subtitles in that specific language. List is not exhaustive. | [optional] 
 **page** | **int**| Specifies the page number for results. Each page contains at most 50 results. | [optional] [default to 1]
 **category** | **str**| Filters results to include only videos matching the exact category string provided. | [optional] 
 **exclude_category** | **str**| A comma-delimited list of categories to exclude from the search results. | [optional] 
 **license** | **int**| Filters videos by license type. 1 for Standard YouTube License, 2 for Creative Commons License. | [optional] [default to 2]
 **max_views** | **int**| Filters videos to include only those with views up to this maximum number. | [optional] [default to 100000]
 **min_views** | **int**| Filters videos to include only those with views equal to or greater than this minimum number. | [optional] [default to 1000]
 **max_likes** | **int**| Filters videos to include only those with likes up to this maximum number. | [optional] [default to 100000]
 **min_likes** | **int**| Filters videos to include only those with likes equal to or greater than this minimum number. | [optional] [default to 1000]
 **country** | **int**| Filters videos based on the country code specified by the channel owner (can be unreliable). Requires an integer representing the country code (see main description for mapping). | [optional] [default to 153]
 **channel_id** | **str**| Limits the search to a specific YouTube channel ID. | [optional] 
 **title** | **str**| Filters results based on a query matching the video title. | [optional] 
 **start_duration** | **int**| Filters videos to include only those with a minimal duration (in seconds) equal to or greater than this value. | [optional] [default to 60]
 **end_duration** | **int**| Filters videos to include only those with a maximal duration (in seconds) equal to or less than this value. | [optional] [default to 3600]
 **search_manual_subs** | **int**| Set to 1 to search within manually created subtitles. By default (or if omitted/set to 0), the search uses automatically generated subtitles. | [optional] [default to 1]
 **start_date** | **date**| Filters videos to include only those published on or after this date (YYYY-MM-DD). | [optional] 
 **end_date** | **date**| Filters videos to include only those published on or before this date (YYYY-MM-DD). | [optional] 

### Return type

[**SubtitleSearchResponse**](SubtitleSearchResponse.md)

### Authorization

[rapidApiKey](../README.md#rapidApiKey), [rapidApiHost](../README.md#rapidApiHost)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | Successful search results containing videos matching the subtitle query. |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

