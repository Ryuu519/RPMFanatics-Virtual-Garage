package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/services"
)

type CarHandler struct {
	cars *services.CarService
}

func NewCarHandler(cars *services.CarService) *CarHandler {
	return &CarHandler{cars: cars}
}

type carRequest struct {
	Make        string `json:"make" binding:"required"`
	Model       string `json:"model" binding:"required"`
	Year        int    `json:"year" binding:"required"`
	Engine      string `json:"engine"`
	Horsepower  int    `json:"horsepower" binding:"required"`
	FuelType    string `json:"fuel_type" binding:"required"`
	Description string `json:"description"`
}

func handleCarError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrValidation):
		response.Error(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrForbidden):
		response.Error(c, http.StatusForbidden, "you do not have permission for this action")
	case errors.Is(err, services.ErrCarNotFound):
		response.Error(c, http.StatusNotFound, "car not found")
	default:
		response.Error(c, http.StatusInternalServerError, "internal server error")
	}
}

func parseID(c *gin.Context) (uint, bool) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return uint(id), true
}

func (r carRequest) toInput() services.CarInput {
	return services.CarInput{
		Make:        r.Make,
		Model:       r.Model,
		Year:        r.Year,
		Engine:      r.Engine,
		Horsepower:  r.Horsepower,
		FuelType:    r.FuelType,
		Description: r.Description,
	}
}

func (h *CarHandler) Create(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		return
	}

	var req carRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	car, err := h.cars.Create(userID, req.toInput())
	if err != nil {
		handleCarError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, car)
}

func (h *CarHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	car, err := h.cars.GetByID(id)
	if err != nil {
		handleCarError(c, err)
		return
	}

	response.Success(c, http.StatusOK, car)
}

func (h *CarHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	var req carRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	car, err := h.cars.Update(id, userID, role, req.toInput())
	if err != nil {
		handleCarError(c, err)
		return
	}

	response.Success(c, http.StatusOK, car)
}

func (h *CarHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	if err := h.cars.Delete(id, userID, role); err != nil {
		handleCarError(c, err)
		return
	}

	response.Success(c, http.StatusOK, nil)
}
