package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	go_client "filmot/go_client"
)

type RequestData struct {
	Spec      Spec             `json:"spec"`
	Scheduler SchedulerProcess `json:"scheduler_process"`
}

type Spec struct {
	Name      string                      `json:"name"`
	URL       string                      `json:"url"`
	Headers   map[string]string           `json:"headers"`
	Endpoints map[string][]EndpointParams `json:"endpoints"`
}

type EndpointParams struct {
	Default  interface{}   `json:"default"`
	Enum     []interface{} `json:"enum"`
	Name     string        `json:"name"`
	In       string        `json:"in"`
	Type     string        `json:"type"`
	Required bool          `json:"required"`
}

type SchedulerProcess struct {
	Method      string                 `json:"method"`
	Endpoint    string                 `json:"endpoint"`
	QueryParams map[string]interface{} `json:"query_params"`
	UrlParams   map[string]interface{} `json:"url_params"`
	ReqBody     interface{}            `json:"req_body"`
}

func main() {
	var requestData RequestData
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
		os.Exit(1)
	}

	if err := json.Unmarshal(input, &requestData); err != nil {
		fmt.Fprintf(os.Stderr, "Error unmarshaling JSON: %v\n", err)
		os.Exit(1)
	}

	cfg := go_client.NewConfiguration()
	cfg.AddDefaultHeader("x-rapidapi-key", requestData.Spec.Headers["x-rapidapi-key"])
	cfg.AddDefaultHeader("x-rapidapi-host", requestData.Spec.Headers["x-rapidapi-host"])
	client := go_client.NewAPIClient(cfg)

	ctx := context.Background()

	switch requestData.Scheduler.Endpoint {
	case "/getsearchsubtitles":
		handleSubtitleSearch(ctx, client, requestData.Scheduler)
	case "/getsearchchannels":
		handleChannelSearch(ctx, client, requestData.Scheduler)
	default:
		fmt.Fprintf(os.Stderr, "Unknown endpoint: %s\n", requestData.Scheduler.Endpoint)
		os.Exit(1)
	}
}

func handleSubtitleSearch(ctx context.Context, client *go_client.APIClient, scheduler SchedulerProcess) {
	api := client.SubtitleSearchAPI
	req := api.GetsearchsubtitlesGet(ctx)

	if query, ok := scheduler.QueryParams["query"].(string); ok {
		req = req.Query(query)
	} else {
		fmt.Fprintln(os.Stderr, "Missing required parameter: query")
		os.Exit(1)
	}

	if channel, ok := scheduler.QueryParams["channel"].(string); ok {
		req = req.Channel(channel)
	}
	if channelCount, ok := scheduler.QueryParams["channelCount"].(float64); ok {
		req = req.ChannelCount(int32(channelCount))
	}
	if queryVideoID, ok := scheduler.QueryParams["queryVideoID"].(string); ok {
		req = req.QueryVideoID(queryVideoID)
	}
	if lang, ok := scheduler.QueryParams["lang"].(string); ok {
		req = req.Lang(lang)
	}
	if page, ok := scheduler.QueryParams["page"].(float64); ok {
		req = req.Page(int32(page))
	}
	if category, ok := scheduler.QueryParams["category"].(string); ok {
		req = req.Category(category)
	}
	if excludeCategory, ok := scheduler.QueryParams["excludeCategory"].(string); ok {
		req = req.ExcludeCategory(excludeCategory)
	}
	if license, ok := scheduler.QueryParams["license"].(float64); ok {
		req = req.License(int32(license))
	}
	if maxViews, ok := scheduler.QueryParams["maxViews"].(float64); ok {
		req = req.MaxViews(int32(maxViews))
	}
	if minViews, ok := scheduler.QueryParams["minViews"].(float64); ok {
		req = req.MinViews(int32(minViews))
	}
	if maxLikes, ok := scheduler.QueryParams["maxLikes"].(float64); ok {
		req = req.MaxLikes(int32(maxLikes))
	}
	if minLikes, ok := scheduler.QueryParams["minLikes"].(float64); ok {
		req = req.MinLikes(int32(minLikes))
	}
	if country, ok := scheduler.QueryParams["country"].(float64); ok {
		req = req.Country(int32(country))
	}
	if channelID, ok := scheduler.QueryParams["channelID"].(string); ok {
		req = req.ChannelID(channelID)
	}
	if title, ok := scheduler.QueryParams["title"].(string); ok {
		req = req.Title(title)
	}
	if startDuration, ok := scheduler.QueryParams["startDuration"].(float64); ok {
		req = req.StartDuration(int32(startDuration))
	}
	if endDuration, ok := scheduler.QueryParams["endDuration"].(float64); ok {
		req = req.EndDuration(int32(endDuration))
	}
	if searchManualSubs, ok := scheduler.QueryParams["searchManualSubs"].(float64); ok {
		req = req.SearchManualSubs(int32(searchManualSubs))
	}
	if startDate, ok := scheduler.QueryParams["startDate"].(string); ok {
		req = req.StartDate(startDate)
	}
	if endDate, ok := scheduler.QueryParams["endDate"].(string); ok {
		req = req.EndDate(endDate)
	}

	resp, r, err := api.GetsearchsubtitlesGetExecute(req)
	if err != nil {
		if err.Error() == "undefined response type" && r != nil && r.StatusCode >= 200 && r.StatusCode < 300 {
			resp2, err := readResponseBody(r)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(1)
			}
			fmt.Fprintln(os.Stderr, resp2)
			return
		}
		fmt.Fprintf(os.Stderr, "Error when calling 'SubtitleSearchAPI.GetsearchsubtitlesGet': %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		os.Exit(1)
	}

	json.NewEncoder(os.Stdout).Encode(resp)
}

func handleChannelSearch(ctx context.Context, client *go_client.APIClient, scheduler SchedulerProcess) {
	api := client.ChannelSearchAPI
	req := api.GetsearchchannelsGet(ctx)

	if term, ok := scheduler.QueryParams["term"].(string); ok {
		req = req.Term(term)
	} else {
		fmt.Fprintln(os.Stderr, "Missing required parameter: term")
		os.Exit(1)
	}

	resp, r, err := api.GetsearchchannelsGetExecute(req)
	if err != nil {
		if err.Error() == "undefined response type" && r != nil && r.StatusCode >= 200 && r.StatusCode < 300 {
			resp2, err := readResponseBody(r)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(1)
			}
			fmt.Fprintln(os.Stderr, resp2)
			return
		}
		fmt.Fprintf(os.Stderr, "Error when calling 'ChannelSearchAPI.GetsearchchannelsGet': %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
		os.Exit(1)
	}

	json.NewEncoder(os.Stdout).Encode(resp)
}

// readResponseBody lê e processa o corpo da resposta HTTP
func readResponseBody(r *http.Response) (string, error) {
	bodyRes, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}

	// Valida se é JSON válido
	var jsonCheck interface{}
	if err := json.Unmarshal(bodyRes, &jsonCheck); err == nil {
		return string(bodyRes), nil
	}

	// Se não for JSON válido, retorna como string dentro de um objeto JSON
	result := map[string]interface{}{
		"raw_response": string(bodyRes),
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal raw response: %v", err)
	}

	return string(resultJSON), nil
}
