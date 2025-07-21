package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	openapiclient "filmot/go_client"
)

type InputData struct {
	Spec             SpecData             `json:"spec"`
	SchedulerProcess SchedulerProcessData `json:"scheduler_process"`
}

type SpecData struct {
	HeadersKeys map[string]interface{}      `json:"headers_keys"`
	Headers     map[string]interface{}      `json:"headers"`
	URL         string                      `json:"url"`
	Endpoints   map[string][]EndpointParams `json:"endpoints"`
}

type EndpointParams struct {
	Default  interface{}   `json:"default"`
	Enum     []interface{} `json:"enum"`
	Name     string        `json:"name"`
	In       string        `json:"in"`
	Type     string        `json:"type"`
	Required bool          `json:"required"`
}

type SchedulerProcessData struct {
	Method      string                 `json:"method"`
	Endpoint    string                 `json:"endpoint"`
	QueryParams map[string]interface{} `json:"query_params"`
	URLParams   map[string]interface{} `json:"url_params"`
	ReqBody     map[string]interface{} `json:"req_body"`
}

func main() {
	inputData, err := readInputFromStdin()
	if err != nil {
		handleError(fmt.Sprintf("Error reading input: %v", err))
		return
	}

	configuration := setupConfiguration(inputData.Spec)
	apiClient := openapiclient.NewAPIClient(configuration)

	result, err := executeAPICall(apiClient, inputData.SchedulerProcess)
	if err != nil {
		handleError(fmt.Sprintf("Error executing API call: %v", err))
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

func setupConfiguration(spec SpecData) *openapiclient.Configuration {
	configuration := openapiclient.NewConfiguration()

	if spec.URL != "" {
		configuration.Servers = openapiclient.ServerConfigurations{
			{
				URL: spec.URL,
			},
		}
	}

	for key, value := range spec.Headers {
		if strValue, ok := value.(string); ok {
			configuration.AddDefaultHeader(key, strValue)
		}
	}

	return configuration
}

func executeAPICall(apiClient *openapiclient.APIClient, schedulerProcess SchedulerProcessData) (string, error) {
	ctx := context.Background()

	switch schedulerProcess.Method {
	case "GET":
		switch schedulerProcess.Endpoint {
		case "/getsearchchannels":
			return executeChannelSearch(ctx, apiClient, schedulerProcess.QueryParams)
		case "/getsearchsubtitles":
			return executeSubtitleSearch(ctx, apiClient, schedulerProcess.QueryParams)
		default:
			return "", fmt.Errorf("unsupported endpoint: %s", schedulerProcess.Endpoint)
		}
	default:
		return "", fmt.Errorf("unsupported method: %s", schedulerProcess.Method)
	}
}

func executeChannelSearch(ctx context.Context, apiClient *openapiclient.APIClient, queryParams map[string]interface{}) (string, error) {
	request := apiClient.ChannelSearchAPI.GetsearchchannelsGet(ctx)

	if term, exists := queryParams["term"]; exists {
		if termStr, ok := term.(string); ok {
			request = request.Term(termStr)
		}
	}

	resp, r, err := request.Execute()
	if err != nil {
		if err.Error() != "undefined response type" && (r.StatusCode < 200 || r.StatusCode >= 300) {
			return "", fmt.Errorf("API call failed: %v", err)
		}
	}
	defer r.Body.Close()

	if resp != nil {
		respJSON, err := json.Marshal(resp)
		if err != nil {
			return "", fmt.Errorf("failed to marshal response: %v", err)
		}
		return string(respJSON), nil
	}

	bodyRes, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}

	return string(bodyRes), nil
}

func executeSubtitleSearch(ctx context.Context, apiClient *openapiclient.APIClient, queryParams map[string]interface{}) (string, error) {
	request := apiClient.SubtitleSearchAPI.GetsearchsubtitlesGet(ctx)

	if query, exists := queryParams["query"]; exists {
		if queryStr, ok := query.(string); ok {
			request = request.Query(queryStr)
		}
	}

	if channel, exists := queryParams["channel"]; exists {
		if channelStr, ok := channel.(string); ok {
			request = request.Channel(channelStr)
		}
	}

	if channelCount, exists := queryParams["channelCount"]; exists {
		if val := convertToInt32(channelCount); val != nil {
			request = request.ChannelCount(*val)
		}
	}

	if queryVideoID, exists := queryParams["queryVideoID"]; exists {
		if queryVideoIDStr, ok := queryVideoID.(string); ok {
			request = request.QueryVideoID(queryVideoIDStr)
		}
	}

	if lang, exists := queryParams["lang"]; exists {
		if langStr, ok := lang.(string); ok {
			request = request.Lang(langStr)
		}
	}

	if page, exists := queryParams["page"]; exists {
		if val := convertToInt32(page); val != nil {
			request = request.Page(*val)
		}
	}

	if category, exists := queryParams["category"]; exists {
		if categoryStr, ok := category.(string); ok {
			request = request.Category(categoryStr)
		}
	}

	if excludeCategory, exists := queryParams["excludeCategory"]; exists {
		if excludeCategoryStr, ok := excludeCategory.(string); ok {
			request = request.ExcludeCategory(excludeCategoryStr)
		}
	}

	if license, exists := queryParams["license"]; exists {
		if val := convertToInt32(license); val != nil {
			request = request.License(*val)
		}
	}

	if maxViews, exists := queryParams["maxViews"]; exists {
		if val := convertToInt32(maxViews); val != nil {
			request = request.MaxViews(*val)
		}
	}

	if minViews, exists := queryParams["minViews"]; exists {
		if val := convertToInt32(minViews); val != nil {
			request = request.MinViews(*val)
		}
	}

	if maxLikes, exists := queryParams["maxLikes"]; exists {
		if val := convertToInt32(maxLikes); val != nil {
			request = request.MaxLikes(*val)
		}
	}

	if minLikes, exists := queryParams["minLikes"]; exists {
		if val := convertToInt32(minLikes); val != nil {
			request = request.MinLikes(*val)
		}
	}

	if country, exists := queryParams["country"]; exists {
		if val := convertToInt32(country); val != nil {
			request = request.Country(*val)
		}
	}

	if channelID, exists := queryParams["channelID"]; exists {
		if channelIDStr, ok := channelID.(string); ok {
			request = request.ChannelID(channelIDStr)
		}
	}

	if title, exists := queryParams["title"]; exists {
		if titleStr, ok := title.(string); ok {
			request = request.Title(titleStr)
		}
	}

	if startDuration, exists := queryParams["startDuration"]; exists {
		if val := convertToInt32(startDuration); val != nil {
			request = request.StartDuration(*val)
		}
	}

	if endDuration, exists := queryParams["endDuration"]; exists {
		if val := convertToInt32(endDuration); val != nil {
			request = request.EndDuration(*val)
		}
	}

	if searchManualSubs, exists := queryParams["searchManualSubs"]; exists {
		if val := convertToInt32(searchManualSubs); val != nil {
			request = request.SearchManualSubs(*val)
		}
	}

	if startDate, exists := queryParams["startDate"]; exists {
		if startDateStr, ok := startDate.(string); ok {
			request = request.StartDate(startDateStr)
		}
	}

	if endDate, exists := queryParams["endDate"]; exists {
		if endDateStr, ok := endDate.(string); ok {
			request = request.EndDate(endDateStr)
		}
	}

	resp, r, err := request.Execute()
	if err != nil {
		return "", fmt.Errorf("API call failed: %v", err)
	}
	defer r.Body.Close()

	if resp != nil {
		respJSON, err := json.Marshal(resp)
		if err != nil {
			return "", fmt.Errorf("failed to marshal response: %v", err)
		}
		return string(respJSON), nil
	}

	bodyRes, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}

	return string(bodyRes), nil
}

func convertToInt32(value interface{}) *int32 {
	switch v := value.(type) {
	case float64:
		val := int32(v)
		return &val
	case int:
		val := int32(v)
		return &val
	case int32:
		return &v
	case string:
		if intVal, err := strconv.Atoi(v); err == nil {
			val := int32(intVal)
			return &val
		}
	}
	return nil
}

func handleError(message string) {
	errorResponse := map[string]interface{}{
		"error":   true,
		"message": message,
	}

	jsonResponse, _ := json.Marshal(errorResponse)
	fmt.Print(string(jsonResponse))
}
