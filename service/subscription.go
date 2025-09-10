package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/m1ll3r1337/SubscriptionService/db/sqlc"
	"github.com/m1ll3r1337/SubscriptionService/errors"
	"github.com/m1ll3r1337/SubscriptionService/models"
	"go.uber.org/zap"
)

type SubscriptionService struct {
	store db.Store
	log   *zap.Logger
}

func NewSubscriptionService(store db.Store, log *zap.Logger) SubscriptionService {
	return SubscriptionService{
		store: store,
		log:   log,
	}
}

func (s *SubscriptionService) CreateSubscription(ctx context.Context, params models.CreateSubscriptionParams) (models.Subscription, error) {
	pgEndDate := pgtype.Date{
		Time:  params.EndDate,
		Valid: !params.EndDate.IsZero(),
	}

	sub, err := s.store.CreateSubscription(ctx, db.CreateSubscriptionParams{
		ID:          uuid.New(),
		ServiceName: params.ServiceName,
		Price:       int32(params.Price),
		UserID:      params.UserID,
		StartDate:   params.StartDate,
		EndDate:     pgEndDate,
	})

	if err != nil {
		if isDuplicateError(err) {
			s.log.Warn("Duplicate subscription attempt",
				zap.String("service", params.ServiceName),
				zap.String("user_id", params.UserID.String()),
			)
			return models.Subscription{}, errors.ErrDuplicate
		}

		s.log.Error("Database error creating subscription",
			zap.Error(err),
			zap.String("service", params.ServiceName),
			zap.String("user_id", params.UserID.String()),
		)
		return models.Subscription{}, fmt.Errorf("database error: %w", err)
	}

	result := models.Subscription{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       int(sub.Price),
		UserID:      sub.UserID,
		StartDate:   sub.StartDate,
	}

	if sub.EndDate.Valid {
		result.EndDate = sub.EndDate.Time
	}

	s.log.Info("Subscription created",
		zap.String("id", result.ID.String()),
		zap.String("service", result.ServiceName),
	)

	return result, nil
}

func (s *SubscriptionService) UpdateSubscription(ctx context.Context, params models.UpdateSubscriptionParams) (models.Subscription, error) {
	s.log.Info("Updating subscription",
		zap.String("subscription_id", params.ID.String()),
		zap.Int("price", params.Price),
		zap.Time("start_date", params.StartDate),
		zap.Time("end_date", params.EndDate),
	)

	pgEndDate := pgtype.Date{
		Time:  params.EndDate,
		Valid: !params.EndDate.IsZero(),
	}

	old, err := s.store.GetSubscription(ctx, params.ID)
	if err != nil {
		if isErrorNotFound(err) {
			return models.Subscription{}, errors.ErrNotFound
		}
		s.log.Error("Failed to update subscription",
			zap.String("id", params.ID.String()),
			zap.Error(err),
			zap.Int("price", params.Price),
		)
		return models.Subscription{}, fmt.Errorf("database error: %w", err)
	}

	newStartDate := old.StartDate
	if !params.StartDate.IsZero() {
		newStartDate = params.StartDate
	}

	if pgEndDate.Valid && params.EndDate.Before(newStartDate) {
		s.log.Warn("Invalid end date attempt",
			zap.String("id", params.ID.String()),
			zap.Time("start_date", old.StartDate),
			zap.Time("attempted_end_date", params.EndDate),
		)
		return models.Subscription{}, errors.ErrInvalidEndDate
	}

	s.log.Debug("Prepared update parameters",
		zap.String("id", params.ID.String()),
		zap.Int("price", params.Price),
		zap.Time("start_date_value", newStartDate),
		zap.Bool("end_date_valid", pgEndDate.Valid),
		zap.Time("end_date_value", pgEndDate.Time),
	)

	sub, err := s.store.UpdateSubscription(ctx, db.UpdateSubscriptionParams{
		ID:        params.ID,
		Price:     int32(params.Price),
		StartDate: newStartDate,
		EndDate:   pgEndDate,
	})

	if err != nil {
		if isErrorNotFound(err) {
			return models.Subscription{}, errors.ErrNotFound
		}
		s.log.Error("Failed to update subscription",
			zap.String("id", params.ID.String()),
			zap.Error(err),
			zap.Int("price", params.Price),
		)
		return models.Subscription{}, fmt.Errorf("database error: %w", err)
	}

	result := models.Subscription{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       int(sub.Price),
		UserID:      sub.UserID,
		StartDate:   sub.StartDate,
	}

	if sub.EndDate.Valid {
		result.EndDate = sub.EndDate.Time
	}

	s.log.Info("Subscription updated successfully",
		zap.String("id", result.ID.String()),
		zap.String("service", result.ServiceName),
		zap.Int("price", result.Price),
		zap.Time("end_date", result.EndDate),
	)

	return result, nil
}

func (s *SubscriptionService) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	s.log.Info("Deleting subscription",
		zap.String("subscription_id", id.String()),
	)

	_, err := s.store.GetSubscription(ctx, id)
	if err != nil {
		if isErrorNotFound(err) {
			return errors.ErrNotFound
		}
		s.log.Error("Failed to delete subscription",
			zap.String("id", id.String()),
			zap.Error(err),
		)
		return fmt.Errorf("database error: %w", err)
	}

	err = s.store.DeleteSubscription(ctx, id)
	if err != nil {
		s.log.Error("Failed to delete subscription",
			zap.String("id", id.String()),
			zap.Error(err),
		)
		return fmt.Errorf("database error: %w", err)
	}

	s.log.Info("Subscription deleted successfully",
		zap.String("id", id.String()),
	)

	return nil
}

func (s *SubscriptionService) GetSubscription(ctx context.Context, id uuid.UUID) (models.Subscription, error) {
	s.log.Debug("Getting subscription",
		zap.String("subscription_id", id.String()),
	)

	sub, err := s.store.GetSubscription(ctx, id)
	if err != nil {
		if isErrorNotFound(err) {
			s.log.Warn("Subscription not found",
				zap.String("id", id.String()),
				zap.Error(err),
			)
			return models.Subscription{}, errors.ErrNotFound
		}

		s.log.Error("Failed to get subscription",
			zap.String("id", id.String()),
			zap.Error(err),
		)
		return models.Subscription{}, fmt.Errorf("database error: %w", err)
	}

	result := models.Subscription{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       int(sub.Price),
		UserID:      sub.UserID,
		StartDate:   sub.StartDate,
	}

	if sub.EndDate.Valid {
		result.EndDate = sub.EndDate.Time
	}

	s.log.Debug("Subscription retrieved",
		zap.String("id", result.ID.String()),
		zap.String("service", result.ServiceName),
	)

	return result, nil
}

func (s *SubscriptionService) ListSubscriptions(ctx context.Context, params models.ListSubscriptionsParams) ([]models.Subscription, models.PaginationMeta, error) {
	s.log.Info("Listing subscriptions",
		zap.Any("user_id", params.UserID),
		zap.String("service_name", params.ServiceName),
		zap.Int("limit", params.Limit),
		zap.Int("page", params.Page),
	)

	offset := (params.Page - 1) * params.Limit

	subs, err := s.store.ListSubscriptions(ctx, db.ListSubscriptionsParams{
		UserID:      params.UserID,
		ServiceName: params.ServiceName,
		Limit:       int32(params.Limit),
		Offset:      int32(offset),
	})

	if err != nil {
		s.log.Error("Failed to list subscriptions",
			zap.Error(err),
			zap.Any("user_id", params.UserID),
			zap.Int("limit", params.Limit),
			zap.Int("offset", offset),
		)
		return nil, models.PaginationMeta{}, fmt.Errorf("database error: %w", err)
	}

	var result []models.Subscription
	for _, sub := range subs {
		res := models.Subscription{
			ID:          sub.ID,
			ServiceName: sub.ServiceName,
			Price:       int(sub.Price),
			UserID:      sub.UserID,
			StartDate:   sub.StartDate,
		}
		if sub.EndDate.Valid {
			res.EndDate = sub.EndDate.Time
		}
		result = append(result, res)
	}

	total := 0
	if len(result) != 0 {
		total = int(subs[0].TotalCount)
	}
	meta := models.PaginationMeta{
		Total:      total,
		Page:       params.Page,
		Limit:      params.Limit,
		TotalPages: calculateTotalPages(total, params.Limit),
	}

	s.log.Info("Subscriptions listed successfully",
		zap.Int("count", len(result)),
		zap.Int("total", total),
		zap.Int("total_pages", meta.TotalPages),
	)

	if len(result) == 0 {
		s.log.Debug("No subscriptions found with given filters",
			zap.Any("user_id", params.UserID),
			zap.String("service_name", params.ServiceName),
		)
	}

	return result, meta, nil
}

func (s *SubscriptionService) CalculateTotalCostForPeriod(ctx context.Context, params models.CountSubscriptionPricePeriodParams) (int, error) {
	s.log.Info("Calculating subscription total cost for period",
		zap.Any("user_id", params.UserID),
		zap.String("service_name", params.ServiceName),
		zap.Time("start_period", params.StartPeriod),
		zap.Time("end_period", params.EndPeriod),
	)

	if params.StartPeriod.After(params.EndPeriod) {
		s.log.Warn("Invalid period parameters",
			zap.String("reason", "start period after end period"),
			zap.Time("start", params.StartPeriod),
			zap.Time("end", params.EndPeriod),
		)
		return 0, errors.ErrInvalidPeriod
	}

	dbParams := db.CalculateTotalCostForPeriodParams{
		UserID:      params.UserID,
		ServiceName: params.ServiceName,
		StartPeriod: params.StartPeriod,
		EndPeriod:   params.EndPeriod,
	}

	count, err := s.store.CalculateTotalCostForPeriod(ctx, dbParams)
	if err != nil {
		s.log.Error("Failed to calculate total cost",
			zap.Error(err),
			zap.Any("user_id", params.UserID),
			zap.String("service_name", params.ServiceName),
			zap.Time("start_period", params.StartPeriod),
			zap.Time("end_period", params.EndPeriod),
		)
		return 0, fmt.Errorf("database error: %w", err)
	}

	result := int(count)

	s.log.Info("Total cost calculated successfully",
		zap.Int("total_cost", result),
		zap.Any("user_id", params.UserID),
		zap.String("service_name", params.ServiceName),
		zap.Time("start_period", params.StartPeriod),
		zap.Time("end_period", params.EndPeriod),
	)

	return result, nil
}

func isDuplicateError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == pgerrcode.UniqueViolation
	}
	return false
}

func isErrorNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func calculateTotalPages(total int, limit int) int {
	if limit == 0 {
		return 0
	}
	pages := total / limit
	if total%limit > 0 {
		pages++
	}
	return pages
}
