package handlers

import (
	"errors"
	"net/http"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/services"
	"github.com/gin-gonic/gin"
)

type LikeHandler struct {
	likes *services.LikeService
}

func NewLikeHandler(likes *services.LikeService) *LikeHandler {
	return &LikeHandler{likes: likes}
}

func handleLikeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrAlreadyLiked):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrLikeNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	default:
		handleCarError(c, err)
	}
}

func (h *LikeHandler) Like(c *gin.Context) {
	carID, ok := parseID(c)
	if !ok {
		return
	}

	userID, _, ok := currentUser(c)
	if !ok {
		return
	}

	count, err := h.likes.Like(userID, carID)
	if err != nil {
		handleLikeError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, gin.H{"likes": count})
}

func (h *LikeHandler) Unlike(c *gin.Context) {
	carID, ok := parseID(c)
	if !ok {
		return
	}

	userID, _, ok := currentUser(c)
	if !ok {
		return
	}

	count, err := h.likes.Unlike(userID, carID)
	if err != nil {
		handleLikeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"likes": count})
}

func (h *LikeHandler) Count(c *gin.Context) {
	carID, ok := parseID(c)
	if !ok {
		return
	}

	count, err := h.likes.Count(carID)
	if err != nil {
		handleLikeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"likes": count})
}
