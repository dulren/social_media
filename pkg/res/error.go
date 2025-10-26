package res

// ErrorResponse describes a standardized error payload returned by the API.
// swagger:model ErrorResponse
type ErrorResponse struct {
	// Message contains a human readable explanation of the error.
	Message string `json:"message"`
}
