package handler

import (
	"job_platform_back/internal/common/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_id", "invalid id parameter", gin.H{
			"param": name,
		})
		return 0, false
	}
	return id, true
}
