package handlers

import (
	"errors"
	"net/http"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/response"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/services"
	"github.com/gin-gonic/gin"
)

type MeetHandler struct {
	meets *services.MeetService
}

func NewMeetHandler(meets *services.MeetService) *MeetHandler {
	return &MeetHandler{meets: meets}
}

type meetRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	City        string `json:"city" binding:"required"`
	Location    string `json:"location" binding:"required"`
	StartsAt    string `json:"starts_at" binding:"required"`
	EndsAt      string `json:"ends_at" binding:"required"`
	Capacity    int    `json:"capacity" binding:"required"`
}

func (r meetRequest) toInput() services.MeetInput {
	return services.MeetInput{
		Title:       r.Title,
		Description: r.Description,
		City:        r.City,
		Location:    r.Location,
		StartsAt:    r.StartsAt,
		EndsAt:      r.EndsAt,
		Capacity:    r.Capacity,
	}
}

type meetRegistrationRequest struct {
	CarID uint `json:"car_id" binding:"required"`
}

func handleMeetError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrMeetNotFound):
		response.Error(c, http.StatusNotFound, "meet not found")
	case errors.Is(err, services.ErrRegistrationNotFound):
		response.Error(c, http.StatusNotFound, "registration not found")
	case errors.Is(err, services.ErrMeetFull),
		errors.Is(err, services.ErrAlreadyRegistered),
		errors.Is(err, services.ErrMeetEnded),
		errors.Is(err, services.ErrNotPending):
		response.Error(c, http.StatusConflict, err.Error())
	default:
		handleCarError(c, err)
	}
}

func (h *MeetHandler) Create(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		return
	}

	var req meetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	meet, err := h.meets.Create(userID, req.toInput())
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, meet)
}

func (h *MeetHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	meet, err := h.meets.GetDetails(id)
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, meet)
}

func (h *MeetHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	var req meetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	meet, err := h.meets.Update(id, userID, role, req.toInput())
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, meet)
}

func (h *MeetHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	if err := h.meets.Delete(id, userID, role); err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, nil)
}

func (h *MeetHandler) Register(c *gin.Context) {
	meetID, ok := parseID(c)
	if !ok {
		return
	}

	userID, _, ok := currentUser(c)
	if !ok {
		return
	}

	var req meetRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid input: "+err.Error())
		return
	}

	reg, err := h.meets.Register(meetID, userID, req.CarID)
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, reg)
}

func (h *MeetHandler) Withdraw(c *gin.Context) {
	meetID, ok := parseID(c)
	if !ok {
		return
	}

	userID, _, ok := currentUser(c)
	if !ok {
		return
	}

	if err := h.meets.Withdraw(meetID, userID); err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, nil)
}

func (h *MeetHandler) ListRegistrations(c *gin.Context) {
	meetID, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	regs, err := h.meets.ListRegistrations(meetID, userID, role)
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, regs)
}

func (h *MeetHandler) Approve(c *gin.Context) {
	regID, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	reg, err := h.meets.Approve(regID, userID, role)
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, reg)
}

func (h *MeetHandler) Reject(c *gin.Context) {
	regID, ok := parseID(c)
	if !ok {
		return
	}

	userID, role, ok := currentUser(c)
	if !ok {
		return
	}

	reg, err := h.meets.Reject(regID, userID, role)
	if err != nil {
		handleMeetError(c, err)
		return
	}

	response.Success(c, http.StatusOK, reg)
}
