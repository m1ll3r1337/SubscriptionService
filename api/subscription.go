package api

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/m1ll3r1337/SubscriptionService/errors"
	"github.com/m1ll3r1337/SubscriptionService/models"
	"github.com/m1ll3r1337/SubscriptionService/service"
	"net/http"
	"time"
)

type SubscriptionHandler struct {
	service service.SubscriptionService
}

func NewSubscriptionHandler(service service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" binding:"required"`
	Price       int       `json:"price" binding:"required,gt=0"`
	UserID      uuid.UUID `json:"user_id" binding:"required,uuid"`
	StartDate   string    `json:"start_date" binding:"required,monthyear"`
	EndDate     string    `json:"end_date" binding:"omitempty,monthyear"`
}

type SubscriptionResponse struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date,omitempty"`
}

func (h *SubscriptionHandler) Create(ctx *gin.Context) {
	var req CreateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid request body"))
		return
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid start_date format. Expected MM-YYYY"))
		return
	}

	var endDate time.Time
	if req.EndDate != "" {
		ed, err := time.Parse("01-2006", req.EndDate)
		if err != nil {
			ctx.Error(errors.BadRequest(err, "Invalid end_date format. Expected MM-YYYY"))
			return
		}
		endDate = ed
	}

	if !endDate.IsZero() && startDate.After(endDate) {
		ctx.Error(errors.BadRequest(err, "start_date cannot be after end_date"))
		return
	}

	params := models.CreateSubscriptionParams{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	subscription, err := h.service.CreateSubscription(ctx, params)
	if err != nil {
		switch {
		case errors.Is(err, errors.ErrDuplicate):
			ctx.Error(errors.BadRequest(err, "Subscription already exists"))
		default:
			ctx.Error(errors.Internal(err, "Failed to create subscription"))
		}
		return
	}

	response := SubscriptionResponse{
		ID:          subscription.ID,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID,
		StartDate:   formatDate(subscription.StartDate),
	}

	if !subscription.EndDate.IsZero() {
		response.EndDate = formatDate(subscription.EndDate)
	}

	ctx.JSON(http.StatusOK, response)
}

type UpdateSubscriptionRequest struct {
	Price     int    `json:"price" binding:"required,gt=0"`
	StartDate string `json:"start_date" binding:"monthyear"`
	EndDate   string `json:"end_date" binding:"omitempty,monthyear"`
}

func (h *SubscriptionHandler) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid subscription ID format"))
		return
	}

	var req UpdateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid request body"))
		return
	}

	var startDate time.Time
	if req.EndDate != "" {
		sd, err := time.Parse("01-2006", req.StartDate)
		if err != nil {
			ctx.Error(errors.BadRequest(err, "Invalid start_date format. Expected MM-YYYY"))
			return
		}
		startDate = sd
	}

	var endDate time.Time
	if req.EndDate != "" {
		ed, err := time.Parse("01-2006", req.EndDate)
		if err != nil {
			ctx.Error(errors.BadRequest(err, "Invalid end_date format. Expected MM-YYYY"))
			return
		}
		endDate = ed
	}

	sub, err := h.service.UpdateSubscription(ctx, models.UpdateSubscriptionParams{
		ID:        id,
		Price:     req.Price,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			ctx.Error(errors.NotFound(err, "Subscription doesn't exists"))
		case errors.Is(err, errors.ErrInvalidEndDate):
			ctx.Error(errors.BadRequest(err, "end date cannot be after the start date"))
		default:
			ctx.Error(errors.Internal(err, "Failed to update subscription"))
		}

		return
	}

	resp := SubscriptionResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   formatDate(sub.StartDate),
	}

	if !sub.EndDate.IsZero() {
		resp.EndDate = formatDate(sub.EndDate)
	}

	ctx.JSON(http.StatusOK, resp)
}

func (h *SubscriptionHandler) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid subscription ID format"))
		return
	}

	err = h.service.DeleteSubscription(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			ctx.Error(errors.NotFound(err, "Subscription doesn't exists"))
		default:
			ctx.Error(errors.Internal(err, "Failed to delete subscription"))
		}

		return
	}

	ctx.Status(http.StatusOK)
}

func (h *SubscriptionHandler) Get(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid user ID format"))
		return
	}

	sub, err := h.service.GetSubscription(ctx, id)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			ctx.Error(errors.NotFound(err, "Subscription doesn't exists"))
			return
		}

		ctx.Error(errors.Internal(err, "Failed to get subscription"))
		return
	}

	resp := SubscriptionResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   formatDate(sub.StartDate),
	}

	if !sub.EndDate.IsZero() {
		resp.EndDate = formatDate(sub.EndDate)
	}

	ctx.JSON(http.StatusOK, resp)
}

type ListSubscriptionsRequest struct {
	UserID      string `form:"user_id" binding:"omitempty,uuid"`
	ServiceName string `form:"service_name" binding:"omitempty"`
	Limit       int    `form:"limit" binding:"omitempty,gt=0,lte=100"`
	Page        int    `form:"page" binding:"omitempty,gt=0"`
}

type ListSubscriptionsResponse struct {
	Data []SubscriptionResponse `json:"data"`
	Meta PaginationMeta         `json:"meta"`
}

type PaginationMeta struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"total_pages"`
}

func (h *SubscriptionHandler) List(ctx *gin.Context) {
	var req ListSubscriptionsRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid query parameters"))
		return
	}

	if req.Limit == 0 {
		req.Limit = 10
	}
	if req.Page == 0 {
		req.Page = 1
	}

	id, err := uuid.Parse(req.UserID)
	if err != nil && id != uuid.Nil {
		ctx.Error(errors.BadRequest(err, "Invalid user ID format"))
		return
	}

	params := models.ListSubscriptionsParams{
		UserID:      id,
		ServiceName: req.ServiceName,
		Limit:       req.Limit,
		Page:        req.Page,
	}

	subs, meta, err := h.service.ListSubscriptions(ctx, params)
	if err != nil {
		ctx.Error(errors.Internal(err, "Failed to list subscriptions"))
		return
	}

	var resp ListSubscriptionsResponse
	resp.Data = make([]SubscriptionResponse, 0)
	for _, sub := range subs {
		res := SubscriptionResponse{
			ID:          sub.ID,
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserID:      sub.UserID,
			StartDate:   formatDate(sub.StartDate),
		}
		if !sub.EndDate.IsZero() {
			res.EndDate = formatDate(sub.EndDate)
		}

		resp.Data = append(resp.Data, res)
	}

	resp.Meta = PaginationMeta{
		Total:      meta.Total,
		Page:       meta.Page,
		Limit:      meta.Limit,
		TotalPages: meta.TotalPages,
	}

	ctx.JSON(http.StatusOK, resp)
}

type CalculateSubscriptionRequest struct {
	UserID      string `form:"user_id" binding:"omitempty,uuid"`
	ServiceName string `form:"service_name" binding:"omitempty"`
	StartPeriod string `form:"start_period" binding:"required,monthyear"`
	EndPeriod   string `form:"end_period" binding:"required,monthyear"`
}

type TotalCostResponse struct {
	TotalCost int `json:"total_cost"`
}

func (h *SubscriptionHandler) CalculateTotalCostForPeriod(ctx *gin.Context) {
	var req CalculateSubscriptionRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid query parameters"))
		return
	}

	startPeriod, err := time.Parse("01-2006", req.StartPeriod)
	if err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid start period format. Expected MM-YYYY"))
		return
	}

	endPeriod, err := time.Parse("01-2006", req.EndPeriod)
	if err != nil {
		ctx.Error(errors.BadRequest(err, "Invalid end period format. Expected MM-YYYY"))
		return
	}

	if startPeriod.After(endPeriod) {
		ctx.Error(errors.BadRequest(err, "end period cannot be after the start period"))
		return
	}

	id, err := uuid.Parse(req.UserID)
	if err != nil && id != uuid.Nil {
		ctx.Error(errors.BadRequest(err, "Invalid user ID format"))
		return
	}

	sum, err := h.service.CalculateTotalCostForPeriod(ctx, models.CountSubscriptionPricePeriodParams{
		ServiceName: req.ServiceName,
		StartPeriod: startPeriod,
		EndPeriod:   endPeriod,
		UserID:      id,
	})
	if err != nil {
		ctx.Error(errors.Internal(err, "Failed to calculate total cost for period"))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"Calculated sum": sum})
}

func formatDate(t time.Time) string {
	return t.Format("01-2006")
}
