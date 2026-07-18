package response

// Response represents the standard wrapper for successful API responses
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    interface{} `json:"meta,omitempty"`
	Error   interface{} `json:"error"`
}

// Success wraps any data payload into a standardized Response
func Success(data interface{}, meta interface{}) Response {
	return Response{
		Success: true,
		Data:    data,
		Meta:    meta,
		Error:   nil,
	}
}
