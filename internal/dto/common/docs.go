package common

// ErrorBody documents the error envelope returned by go-response.
// Samakan field-nya dengan JSON error asli.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
