import openapi_client
import os
import json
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
configuration.api_key['rapidApiHost'] = os.environ["API_HOST"]

# Uncomment below to setup prefix (e.g. Bearer) for API key, if needed
# configuration.api_key_prefix['rapidApiHost'] = 'Bearer'


# Enter a context with an instance of the API client
with openapi_client.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = openapi_client.SubtitleSearchApi(api_client)
    query = "hello world" # str | Query to filter by the channel name or handle.

    try:
        # Find YouTube Channels
        api_response = api_instance.getsearchsubtitles_get(query=query)
        # print("The response of SubtitleSearchApi->getsearchsubtitles_get:\n")
        # dict_list = [obj.to_dict() for obj in api_response]
        # pprint(dict_list)

        print(json.dumps(api_response.to_json(), indent=2))
    except ApiException as e:
        print("Exception when calling SubtitleSearchApi->getsearchsubtitles_get: %s\n" % e)