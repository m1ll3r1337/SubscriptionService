package models

import (
	"github.com/google/uuid"
	"time"
)

type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     time.Time
}

type CreateSubscriptionParams struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     time.Time
}

type UpdateSubscriptionParams struct {
	ID        uuid.UUID
	Price     int
	StartDate time.Time
	EndDate   time.Time
}

type ListSubscriptionsParams struct {
	UserID      uuid.UUID
	ServiceName string
	Limit       int
	Page        int
}

type PaginationMeta struct {
	Total      int
	Page       int
	Limit      int
	TotalPages int
}

type CountSubscriptionPricePeriodParams struct {
	StartPeriod time.Time
	EndPeriod   time.Time
	UserID      uuid.UUID
	ServiceName string
}
