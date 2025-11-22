package entities

import "time"

type Subscription struct {
	Id          string     `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	UserId      string     `json:"user_id"`
}

type SubscriptionRequest struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	UserId      string `json:"user_id"`
}

type SubscriptionResponse struct {
	Id          string `json:"id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	UserId      string `json:"user_id"`
}

type TotalPriceResponse struct {
	TotalPrice  int    `json:"total_price"`
	UserId      string `json:"user_id"`
	ServiceName string `json:"service_name"`
}
