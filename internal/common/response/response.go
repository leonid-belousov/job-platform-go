package response

import "github.com/gin-gonic/gin"

type ErrorBody struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{
		"data":  data,
		"meta":  nil,
		"error": nil,
	})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(201, gin.H{
		"data":  data,
		"meta":  nil,
		"error": nil,
	})
}

func NoContent(c *gin.Context) {
	c.Status(204)
}

func Error(c *gin.Context, status int, code, message string, details interface{}) {
	c.JSON(status, gin.H{
		"data": nil,
		"meta": nil,
		"error": ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
