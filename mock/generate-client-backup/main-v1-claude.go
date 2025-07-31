package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	openapiclient "filmot/go_client"
)

// InputData representa a estrutura JSON enviada via stdin
type InputData struct {
	Spec             SpecData             `json:"spec"`
	SchedulerProcess SchedulerProcessData `json:"scheduler_process"`
}

// SpecData contém as configurações do cliente API
type SpecData struct {
	Headers   map[string]interface{} `json:"headers"`
	URL       string                 `json:"url"`
	Endpoints interface{}            `json:"endpoints"`
}

// SchedulerProcessData contém os parâmetros da execução
type SchedulerProcessData struct {
	Method      string                 `json:"method"`
	Endpoint    string                 `json:"endpoint"`
	QueryParams map[string]interface{} `json:"query_params"`
	URLParams   map[string]interface{} `json:"url_params"`
	ReqBody     interface{}            `json:"req_body"`
}

func main() {
	// Lê dados JSON do stdin
	inputData, err := readInputFromStdin()
	if err != nil {
		outputError(fmt.Sprintf("Error reading input: %v", err))
		return
	}

	// Configura o cliente OpenAPI
	configuration := setupConfiguration(inputData.Spec)
	apiClient := openapiclient.NewAPIClient(configuration)

	// Executa a chamada API baseada no endpoint
	result, err := executeAPICall(apiClient, inputData.SchedulerProcess)
	if err != nil {
		outputError(fmt.Sprintf("Error executing API call: %v", err))
		return
	}

	// Retorna o resultado como JSON válido
	fmt.Print(result)
}

// readInputFromStdin lê e parse o JSON do stdin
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

// setupConfiguration configura o cliente OpenAPI com headers e URL
func setupConfiguration(spec SpecData) *openapiclient.Configuration {
	configuration := openapiclient.NewConfiguration()

	// Configura a URL base se fornecida
	if spec.URL != "" {
		configuration.Servers = openapiclient.ServerConfigurations{
			{
				URL: spec.URL,
			},
		}
	}

	// Adiciona headers de configuração
	for key, value := range spec.Headers {
		if strValue, ok := value.(string); ok {
			configuration.AddDefaultHeader(key, strValue)
		}
	}

	return configuration
}

// executeAPICall executa a chamada apropriada baseada no endpoint
func executeAPICall(apiClient *openapiclient.APIClient, schedulerProcess SchedulerProcessData) (string, error) {
	ctx := context.Background()

	switch schedulerProcess.Endpoint {
	case "/getsearchchannels":
		return executeChannelSearch(ctx, apiClient, schedulerProcess.QueryParams)
	case "/getsearchsubtitles":
		return executeSubtitleSearch(ctx, apiClient, schedulerProcess.QueryParams)
	default:
		return "", fmt.Errorf("unsupported endpoint: %s", schedulerProcess.Endpoint)
	}
}

// executeChannelSearch executa busca por canais
func executeChannelSearch(ctx context.Context, apiClient *openapiclient.APIClient, queryParams map[string]interface{}) (string, error) {
	request := apiClient.ChannelSearchAPI.GetsearchchannelsGet(ctx)

	// Aplica parâmetros de query
	if term, exists := queryParams["term"]; exists {
		if termStr, ok := term.(string); ok {
			request = request.Term(termStr)
		}
	}

	// Executa a requisição
	resp, r, err := request.Execute()
	if err != nil {
		// Trata o caso específico de "undefined response type"
		if err.Error() == "undefined response type" && r != nil && r.StatusCode >= 200 && r.StatusCode < 300 {
			return readResponseBody(r)
		}
		return "", fmt.Errorf("API call failed: %v", err)
	}
	defer r.Body.Close()

	// Se temos uma resposta estruturada, serializa como JSON
	if resp != nil {
		respJSON, err := json.Marshal(resp)
		if err != nil {
			return "", fmt.Errorf("failed to marshal response: %v", err)
		}
		return string(respJSON), nil
	}

	// Caso contrário, lê o corpo da resposta
	return readResponseBody(r)
}

// executeSubtitleSearch executa busca por legendas
func executeSubtitleSearch(ctx context.Context, apiClient *openapiclient.APIClient, queryParams map[string]interface{}) (string, error) {
	request := apiClient.SubtitleSearchAPI.GetsearchsubtitlesGet(ctx)

	// Parâmetros obrigatórios
	if query, exists := queryParams["query"]; exists {
		if queryStr, ok := query.(string); ok {
			request = request.Query(queryStr)
		}
	}

	// Parâmetros opcionais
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

	// Executa a requisição
	resp, r, err := request.Execute()
	if err != nil {
		// Trata o caso específico de "undefined response type"
		if err.Error() == "undefined response type" && r != nil && r.StatusCode >= 200 && r.StatusCode < 300 {
			return readResponseBody(r)
		}
		return "", fmt.Errorf("API call failed: %v", err)
	}
	defer r.Body.Close()

	// Se temos uma resposta estruturada, serializa como JSON
	if resp != nil {
		respJSON, err := json.Marshal(resp)
		if err != nil {
			return "", fmt.Errorf("failed to marshal response: %v", err)
		}
		return string(respJSON), nil
	}

	// Caso contrário, lê o corpo da resposta
	return readResponseBody(r)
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

// convertToInt32 converte diferentes tipos para int32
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

// outputError envia uma mensagem de erro formatada como JSON
func outputError(message string) {
	errorResponse := map[string]interface{}{
		"error":   true,
		"message": message,
	}

	jsonResponse, _ := json.Marshal(errorResponse)
	fmt.Print(string(jsonResponse))
}
