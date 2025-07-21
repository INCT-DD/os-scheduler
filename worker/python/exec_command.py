import sys
import json
import requests
from urllib.parse import urlencode

def main():
    try:
        input_data = sys.stdin.read()
        data = json.loads(input_data)

        headers = {}
        spec_headers = data.get("spec", {}).get("headers_keys", {})
        if spec_headers:
            for key in spec_headers:
                if key.lower().startswith("x-rapidapi-") or key.lower() in {"authorization"}:
                    headers[key] = spec_headers[key]

        # Extract headers (only those prefixed or explicitly passed in a 'headers' field)
        # headers = {}
        # if "headers" in data and isinstance(data["headers"], dict):
        #     headers.update(input_data["headers"])
        # else:
        #     for key in data:
        #         if key.lower().startswith("x-rapidapi-") or key.lower() in {"authorization"}:
        #             headers[key] = data[key]

        # Remove reserved keys: url, headers, x-rapidapi-* from query params
        # reserved_keys = set(headers.keys()) | {"url", "headers"}
        # query_params = {k: v for k, v in data.items() if k not in reserved_keys}

        # Extract API domain from spec (default if not provided)
        api_url = data.get("spec", {}).get("url", "https://filmot-tube-metadata-archive.p.rapidapi.com")

        # Extract endpoint from scheduler process
        endpoint = data.get("scheduler_process", {}).get("endpoint", "/getsearchsubtitles")

        # Build the query string
        query_params = data.get("scheduler_process", {}).get("query_params", {})
        if query_params:
            query_string = "?" + urlencode(query_params)
        else:
            query_string = ""

        # Debug path and headers
        # path = api_url + endpoint
        # response = {
        #     "path": path,
        #     "query_string": query_string,
        #     "headers": headers
        # }
        # print(json.dumps(response, indent=2))

        # Build endpoint URL path
        path = api_url + endpoint + query_string

        try:
            response = requests.get(path, headers=headers, params=query_params, timeout=30)
            response.raise_for_status()
            resp_script = response.json()

            print(json.dumps(resp_script, indent=4))
            sys.exit()
        except requests.exceptions.HTTPError as http_err:
            error_response = {
                "error": "HTTPError",
                "message": str(http_err),
                "status_code": response.status_code if 'response' in locals() else None
            }
            
            print(json.dumps(error_response, indent=4))
            sys.exit()
        except ValueError as json_err:
            error_response = {
                "error": "JSONDecodeError",
                "message": str(json_err)
            }

            print(json.dumps(error_response, indent=4))
            sys.exit()
        except Exception as err:
            error_response = {
                "error": "UnexpectedError",
                "message": str(err)
            }

            print(json.dumps(error_response, indent=4))
            sys.exit()
    except Exception as e:
        print(f"Failed request: {e}", file=sys.stderr)
        sys.exit(3)

if __name__ == "__main__":
    main()
