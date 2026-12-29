package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
)

func parseID(c *gin.Context) (uint, bool) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return uint(id), true
}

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
