package models

type Spec struct {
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
