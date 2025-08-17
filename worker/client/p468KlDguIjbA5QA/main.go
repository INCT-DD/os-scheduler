package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	openapi "go_client/go_client"
)

// InputData represents the JSON struct sent via Stdin
type InputData struct {
	Spec             Spec             `json:"spec"`
	SchedulerProcess SchedulerProcess `json:"scheduler_process"`
}

type Spec struct {
	TraceID   string                      `json:"trace_id"`  // Unique ID of the client
	Name      string                      `json:"name"`      // Unique name of the client
	URL       string                      `json:"url"`       // URL domain of the client API
	Headers   map[string]string           `json:"headers"`   // Key-value pair of the Headers the client API expects in the request
	Endpoints map[string][]EndpointParams `json:"endpoints"` // A list of endpoints and their expected parameters. The key of this map is the endpoint in the format METHOD + path. The value is a list of parameters.
}

type EndpointParams struct {
	Default  interface{}   `json:"default"`  // Default value of the parameter, if no value was sent
	Enum     []interface{} `json:"enum"`     // Accepted values for this parameter, if a value that is not on this list is sent, it should give an error
	Name     string        `json:"name"`     // Parameter name
	In       string        `json:"in"`       // Defines how the parameter is sent on the request to the client API, if it is path param or query param
	Type     string        `json:"type"`     // Type of the parameter
	Required bool          `json:"required"` // Defines if the parameter is required or not
}

type SchedulerProcess struct {
	Method      string                 `json:"method"`       // The method of the request to the client API
	Endpoint    string                 `json:"endpoint"`     // The endpoint of the request to the client API
	QueryParams map[string]interface{} `json:"query_params"` // A list of query params of the request to the client API
	UrlParams   map[string]interface{} `json:"url_params"`   // A list of URL params of the request to the client API
	ReqBody     interface{}            `json:"req_body"`     // The payload of the request to the client API
}

func main() {
	inputData, err := readInputFromStdin()
	if err != nil {
		outputError(fmt.Sprintf("Error reading input: %v", err))
		return
	}

	result, err := executeAPICall(inputData)
	if err != nil {
		outputError(fmt.Sprintf("Error executing API call: %v", err))
		return
	}

	fmt.Print(result)
}

func readInputFromStdin() (*InputData, error) {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, err
	}

	var data InputData
	err = json.Unmarshal(input, &data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func outputError(errMsg string) {
	errorResponse := map[string]interface{}{
		"error":   true,
		"message": errMsg,
	}
	jsonBytes, _ := json.Marshal(errorResponse)
	fmt.Print(string(jsonBytes))
}

func executeAPICall(inputData *InputData) (string, error) {
	cfg := openapi.NewConfiguration()
	
	// Set API keys from headers
	ctx := context.Background()
	if inputData.Spec.Headers != nil {
		apiKeys := make(map[string]openapi.APIKey)
		
		if rapidApiKey, ok := inputData.Spec.Headers["x-rapidapi-key"]; ok {
			apiKeys["rapidApiKey"] = openapi.APIKey{Key: rapidApiKey}
		}
		
		if rapidApiHost, ok := inputData.Spec.Headers["x-rapidapi-host"]; ok {
			apiKeys["rapidApiHost"] = openapi.APIKey{Key: rapidApiHost}
		}
		
		ctx = context.WithValue(ctx, openapi.ContextAPIKeys, apiKeys)
	}

	client := openapi.NewAPIClient(cfg)

	// Route to appropriate API call based on method and endpoint
	methodEndpoint := inputData.SchedulerProcess.Method + " " + inputData.SchedulerProcess.Endpoint
	
	switch methodEndpoint {
	case "GET /getsearchsubtitles":
		return executeSubtitleSearch(ctx, client, inputData)
	case "GET /getsearchchannels":
		return executeChannelSearch(ctx, client, inputData)
	default:
		return "", fmt.Errorf("unsupported endpoint: %s", methodEndpoint)
	}
}

func executeSubtitleSearch(ctx context.Context, client *openapi.APIClient, inputData *InputData) (string, error) {
	// Try the generated client first
	req := client.SubtitleSearchAPI.GetsearchsubtitlesGet(ctx)
	
	// Apply query parameters
	qp := inputData.SchedulerProcess.QueryParams
	
	if query, ok := qp["query"].(string); ok {
		req = req.Query(query)
	}
	
	if channel, ok := qp["channel"].(string); ok {
		req = req.Channel(channel)
	}
	
	if channelCount, ok := qp["channelCount"]; ok {
		if val, err := convertToInt32(channelCount); err == nil {
			req = req.ChannelCount(val)
		}
	}
	
	if queryVideoID, ok := qp["queryVideoID"].(string); ok {
		req = req.QueryVideoID(queryVideoID)
	}
	
	if lang, ok := qp["lang"].(string); ok {
		req = req.Lang(lang)
	}
	
	if page, ok := qp["page"]; ok {
		if val, err := convertToInt32(page); err == nil {
			req = req.Page(val)
		}
	}
	
	if category, ok := qp["category"].(string); ok {
		req = req.Category(category)
	}
	
	if excludeCategory, ok := qp["excludeCategory"].(string); ok {
		req = req.ExcludeCategory(excludeCategory)
	}
	
	if license, ok := qp["license"]; ok {
		if val, err := convertToInt32(license); err == nil {
			req = req.License(val)
		}
	}
	
	if maxViews, ok := qp["maxViews"]; ok {
		if val, err := convertToInt32(maxViews); err == nil {
			req = req.MaxViews(val)
		}
	}
	
	if minViews, ok := qp["minViews"]; ok {
		if val, err := convertToInt32(minViews); err == nil {
			req = req.MinViews(val)
		}
	}
	
	if maxLikes, ok := qp["maxLikes"]; ok {
		if val, err := convertToInt32(maxLikes); err == nil {
			req = req.MaxLikes(val)
		}
	}
	
	if minLikes, ok := qp["minLikes"]; ok {
		if val, err := convertToInt32(minLikes); err == nil {
			req = req.MinLikes(val)
		}
	}
	
	if country, ok := qp["country"]; ok {
		if val, err := convertToInt32(country); err == nil {
			req = req.Country(val)
		}
	}
	
	if channelID, ok := qp["channelID"].(string); ok {
		req = req.ChannelID(channelID)
	}
	
	if title, ok := qp["title"].(string); ok {
		req = req.Title(title)
	}
	
	if startDuration, ok := qp["startDuration"]; ok {
		if val, err := convertToInt32(startDuration); err == nil {
			req = req.StartDuration(val)
		}
	}
	
	if endDuration, ok := qp["endDuration"]; ok {
		if val, err := convertToInt32(endDuration); err == nil {
			req = req.EndDuration(val)
		}
	}
	
	if searchManualSubs, ok := qp["searchManualSubs"]; ok {
		if val, err := convertToInt32(searchManualSubs); err == nil {
			req = req.SearchManualSubs(val)
		}
	}
	
	if startDate, ok := qp["startDate"].(string); ok {
		req = req.StartDate(startDate)
	}
	
	if endDate, ok := qp["endDate"].(string); ok {
		req = req.EndDate(endDate)
	}

	resp, _, err := req.Execute()
	if err != nil {
		// Check if the error is related to undefined response type
		if strings.Contains(err.Error(), "undefined response type") {
			// Fallback to manual HTTP request
			return executeSubtitleSearchManual(inputData)
		}
		return "", err
	}

	jsonBytes, err := json.Marshal(resp)
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

func executeChannelSearch(ctx context.Context, client *openapi.APIClient, inputData *InputData) (string, error) {
	req := client.ChannelSearchAPI.GetsearchchannelsGet(ctx)
	
	// Apply query parameters
	qp := inputData.SchedulerProcess.QueryParams
	
	if term, ok := qp["term"].(string); ok {
		req = req.Term(term)
	}

	resp, _, err := req.Execute()
	if err != nil {
		// Check if the error is related to undefined response type
		if strings.Contains(err.Error(), "undefined response type") {
			// Fallback to manual HTTP request
			return executeChannelSearchManual(inputData)
		}
		return "", err
	}

	jsonBytes, err := json.Marshal(resp)
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

func executeSubtitleSearchManual(inputData *InputData) (string, error) {
	baseURL := "https://filmot-tube-metadata-archive.p.rapidapi.com/getsearchsubtitles"
	
	// Build query parameters
	params := url.Values{}
	qp := inputData.SchedulerProcess.QueryParams
	
	for key, value := range qp {
		switch key {
		case "query", "channel", "queryVideoID", "lang", "category", "excludeCategory", "channelID", "title", "startDate", "endDate":
			if str, ok := value.(string); ok {
				params.Add(key, str)
			}
		case "channelCount", "page", "license", "maxViews", "minViews", "maxLikes", "minLikes", "country", "startDuration", "endDuration", "searchManualSubs":
			if val, err := convertToInt32(value); err == nil {
				params.Add(key, strconv.Itoa(int(val)))
			}
		}
	}
	
	// Create request
	reqURL := baseURL + "?" + params.Encode()
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return "", err
	}
	
	// Add headers
	if inputData.Spec.Headers != nil {
		for key, value := range inputData.Spec.Headers {
			req.Header.Set(key, value)
		}
	}
	
	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	// Check if response is successful and try to parse as JSON
	if resp.StatusCode == 200 {
		// Try to validate if it's valid JSON
		var jsonCheck interface{}
		if err := json.Unmarshal(body, &jsonCheck); err == nil {
			// It's valid JSON, return as is
			return string(body), nil
		}
	}
	
	// If not valid JSON or not 200, return error
	return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
}

func executeChannelSearchManual(inputData *InputData) (string, error) {
	baseURL := "https://filmot-tube-metadata-archive.p.rapidapi.com/getsearchchannels"
	
	// Build query parameters
	params := url.Values{}
	qp := inputData.SchedulerProcess.QueryParams
	
	if term, ok := qp["term"].(string); ok {
		params.Add("term", term)
	}
	
	// Create request
	reqURL := baseURL + "?" + params.Encode()
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return "", err
	}
	
	// Add headers
	if inputData.Spec.Headers != nil {
		for key, value := range inputData.Spec.Headers {
			req.Header.Set(key, value)
		}
	}
	
	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	// Check if response is successful and try to parse as JSON
	if resp.StatusCode == 200 {
		// Try to validate if it's valid JSON
		var jsonCheck interface{}
		if err := json.Unmarshal(body, &jsonCheck); err == nil {
			// It's valid JSON, return as is
			return string(body), nil
		}
	}
	
	// If not valid JSON or not 200, return error
	return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
}

func convertToInt32(value interface{}) (int32, error) {
	switch v := value.(type) {
	case int32:
		return v, nil
	case int:
		return int32(v), nil
	case int64:
		return int32(v), nil
	case float64:
		return int32(v), nil
	case string:
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil {
			return 0, err
		}
		return int32(parsed), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to int32", v)
	}
}
