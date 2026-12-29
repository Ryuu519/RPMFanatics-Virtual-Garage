package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
)

func Me(c *gin.Context) {
	response.Success(c, http.StatusOK, gin.H{
		"user_id": c.GetUint("userID"),
		"role":    c.GetString("role"),
	})
}
