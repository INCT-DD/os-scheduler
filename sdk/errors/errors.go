package errors

type Errors struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}
