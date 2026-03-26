package response

import "github.com/gin-gonic/gin"

type Meta struct {
	RequestID string `json:"requestId,omitempty"`
}

type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Success     bool              `json:"success"`
	Message     string            `json:"message"`
	Error       string            `json:"error,omitempty"`
	FieldErrors map[string]string `json:"field_erros,omitempty"`
	Meta        *Meta             `json:"meta,omitempty"`
}

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta: &Meta{
			RequestID: requestIDFromContext(c),
		},
	})
}

func Error(c *gin.Context, statusCode int, message string, err string) {
	c.JSON(statusCode, ErrorResponse{
		Success: false,
		Message: message,
		Error:   err,
		Meta: &Meta{
			RequestID: requestIDFromContext(c),
		},
	})
}

func ValidationError(c *gin.Context, statusCode int, message string, fieldErrors map[string]string) {
	c.JSON(statusCode, ErrorResponse{
		Success:     false,
		Message:     message,
		FieldErrors: fieldErrors,
		Meta: &Meta{
			RequestID: requestIDFromContext(c),
		},
	})
}

func requestIDFromContext(c *gin.Context) string {
	requestID, exists := c.Get("request_id")
	if !exists {
		return ""
	}

	value, ok := requestID.(string)
	if !ok {
		return ""
	}

	return value
}
