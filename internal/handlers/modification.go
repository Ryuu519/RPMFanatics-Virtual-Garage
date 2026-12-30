package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/services"
)

type ModificationHandler struct {
	mods *services.ModificationService
}

func NewModificationHandler(mods *services.ModificationService) *ModificationHandler {
	return &ModificationHandler{mods: mods}
}

type modificationRequest struct {
	Title       string   `json:"title" binding:"required"`
	Category    string   `json:"category" binding:"required"`
	Description string   `json:"description"`
	Date        string   `json:"date" binding:"required"`
	Cost        *float64 `json:"cost"`
}

func (r modificationRequest) toInput() services.ModificationInput {
	return services.ModificationInput{
		Title:       r.Title,
		Category:    r.Category,
		Description: r.Description,
		Date:        r.Date,
		Cost:        r.Cost,
	}
}

func handleModificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrModificationNotFound):
		response.Error(c, http.StatusNotFound, "modification not found")
	case errors.Is(err, services.ErrModificationLimit):
		response.Error(c, http.StatusConflict, err.Error())
	default:
		handleCarError(c, err)
	}
}

func (h *ModificationHandler) Create(c *gin.Context) {
	carID, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	var req modificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	mod, err := h.mods.Create(carID, userID, role, req.toInput())
	if err != nil {
		handleModificationError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, mod)
}

func (h *ModificationHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	var req modificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	mod, err := h.mods.Update(id, userID, role, req.toInput())
	if err != nil {
		handleModificationError(c, err)
		return
	}

	response.Success(c, http.StatusOK, mod)
}

func (h *ModificationHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	if err := h.mods.Delete(id, userID, role); err != nil {
		handleModificationError(c, err)
		return
	}

	response.Success(c, http.StatusOK, nil)
}
