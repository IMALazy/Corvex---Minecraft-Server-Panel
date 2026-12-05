package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type apiError struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, apiError{Error: errorBody{Code: code, Message: message}})
}

func notFound(c *gin.Context) {
	writeError(c, http.StatusNotFound, "NOT_FOUND", "route not found")
}
