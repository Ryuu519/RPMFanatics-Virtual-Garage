package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
)

func currentUser(c *gin.Context) (uint, string, bool) {
	value, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "authentication required")
		return 0, "", false
	}

	userID, ok := value.(uint)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "authentication required")
		return 0, "", false
	}

	return userID, c.GetString("role"), true
}
