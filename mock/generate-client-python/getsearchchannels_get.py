import openapi_client
import os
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
    api_instance = openapi_client.ChannelSearchApi(api_client)
    term = "Science" # str | Query to filter by the channel name or handle.

    try:
        # Find YouTube Channels
        api_response = api_instance.getsearchchannels_get(term=term)
        print("The response of ChannelSearchApi->getsearchchannels_get:\n")
        pprint(api_response)
    except ApiException as e:
        print("Exception when calling ChannelSearchApi->getsearchchannels_get: %s\n" % e)