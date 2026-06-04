package shared

type ErrorResponse struct {
	ErrorCode int    `json:"error_code"`
	Message   string `json:"message"`
}

func NewErrorResponse(statusCode int, message string) ErrorResponse {
	return ErrorResponse{
		ErrorCode: statusCode,
		Message:   message,
	}
}

func (e ErrorResponse) Error() string {
	return e.Message
}
