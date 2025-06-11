import yaml
import sys
import os
import json

def extract_parameters(method_obj):
    params = []
    # Explicit parameters (query, path, header, etc)
    for p in method_obj.get("parameters", []):
        schema = p.get("schema", {})
        params.append({
            "name": p["name"],
            "in": p["in"],
            "required": p.get("required", False),
            "type": schema.get("type"),
            "default": schema.get("default"),
            "enum": schema.get("enum"),
        })
    # Request body fields (requestBody) - for POST, PUT etc
    if "requestBody" in method_obj:
        content = method_obj["requestBody"].get("content", {})
        for content_type, media_obj in content.items():
            if "schema" in media_obj:
                schema = media_obj["schema"]
                if "properties" in schema:
                    for name, prop in schema["properties"].items():
                        params.append({
                            "name": name,
                            "in": "body",
                            "required": name in schema.get("required", []),
                            "type": prop.get("type"),
                            "default": prop.get("default"),
                            "enum": prop.get("enum"),
                        })
    return params

def extract_openapi_data(yaml_path):
    # Check if file exists
    if not os.path.isfile(yaml_path):
        print(f"File not found: {yaml_path}", file=sys.stderr)
        sys.exit(1)

    with open(yaml_path, "r", encoding="utf-8") as f:
        spec = yaml.safe_load(f)

    # Extract server URLs
    servers = [server.get("url") for server in spec.get("servers", []) if "url" in server]
    base_url = servers[0] if servers else ""

    # Extract auth headers from securitySchemes
    headers = []
    security_schemes = spec.get("components", {}).get("securitySchemes", {})
    for _, scheme in security_schemes.items():
        if scheme.get("type") == "apiKey" and scheme.get("in") == "header":
            headers.append(scheme.get("name"))

    # Extract endpoints
    endpoints = {}
    try:
        for path, path_obj in spec["paths"].items():
            for method, method_obj in path_obj.items():
                key = f"{method.upper()} {path}"
                endpoints[key] = extract_parameters(method_obj)
    except Exception as e:
        print(f"Unable to process spec OpenAPI: {e}", file=sys.stderr)
        sys.exit(3)

    # Final JSON structure
    result = {
        "url": base_url,
        "servers": servers,
        "headers": headers,
        "endpoints": endpoints
    }

    return result

def main():
    if len(sys.argv) != 2:
        print("Usage: python generate_client.py <path_to_openapi.yaml>", file=sys.stderr)
        sys.exit(1)

    yaml_path = sys.argv[1]
    result = extract_openapi_data(yaml_path)
    print(json.dumps(result, indent=2))

if __name__ == "__main__":
    main()