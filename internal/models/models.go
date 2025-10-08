package models

import (
	"time"
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Telephone string    `json:"telephone"`
	Nick      string    `json:"nick"`
	Password  string    `json:"password"`
	FullName  string    `json:"full_name"`
	BirthDate time.Time `json:"birth_date"`
	CreatedAt time.Time `json:"created_at"`
}

type Contractor struct {
	ID         string    `json:"id"`
	Email      string    `json:"email"`
	Telephone  string    `json:"telephone"`
	Password   string    `json:"password"`
	Nick       string    `json:"nick"`
	FullName   string    `json:"full_name"`
	Profession string    `json:"profession"`
	BirthDate  time.Time `json:"birth_date"`
	CreatedAt  time.Time `json:"created_at"`
}

type Service struct {
	ID            string    `json:"id"`
	ExecutorID    string    `json:"executor_id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	FullPrice     float64   `json:"full_price"`
	PrepayPercent float64   `json:"prepay_percent"`
	CreatedAt     time.Time `json:"created_at"`
}

type ClientService struct {
	ID        string    `json:"id"`
	ClientID  string    `json:"client_id"`
	ServiceID string    `json:"service_id"`
	Prepaid   bool      `json:"prepaid"`
	FullyPaid bool      `json:"fully_paid"`
	CreatedAt time.Time `json:"created_at"`
}

type Payment struct {
	ID          string    `json:"id"`
	ClientID    string    `json:"client_id"`
	ServiceID   string    `json:"service_id"`
	Amount      float64   `json:"amount"`
	PaymentType string    `json:"payment_type"`
	Status      string    `json:"status"`
	RobokassaID string    `json:"robokassa_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateUserRequest struct {
	Email     string    `json:"email" binding:"required,email"`
	Telephone string    `json:"telephone" binding:"required"`
	Nick      string    `json:"nick" binding:"required"`
	Password  string    `json:"password" binding:"required,min=6"`
	FullName  string    `json:"full_name" binding:"required"`
	BirthDate time.Time `json:"birth_date"`
}

type CreateContractorRequest struct {
	Email      string    `json:"email" binding:"required,email"`
	Telephone  string    `json:"telephone" binding:"required"`
	Nick       string    `json:"nick" binding:"required"`
	Password   string    `json:"password" binding:"required,min=6"`
	FullName   string    `json:"full_name" binding:"required"`
	Profession string    `json:"profession" binding:"required"`
	BirthDate  time.Time `json:"birth_date"`
}

type CreateServiceRequest struct {
	ExecutorID    string  `json:"executor_id" binding:"required"`
	Title         string  `json:"title" binding:"required"`
	Description   string  `json:"description"`
	FullPrice     float64 `json:"full_price" binding:"required,gt=0"`
	PrepayPercent float64 `json:"prepay_percent" binding:"required,gte=0,lte=100"`
}

type CreatePaymentRequest struct {
	ClientID    string  `json:"client_id" binding:"required"`
	ServiceID   string  `json:"service_id" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	PaymentType string  `json:"payment_type" binding:"required"`
}

type RobokassaPaymentRequest struct {
	ClientID  string  `json:"client_id" binding:"required"`
	ServiceID string  `json:"service_id" binding:"required"`
	Amount    float64 `json:"amount" binding:"required,gt=0"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
