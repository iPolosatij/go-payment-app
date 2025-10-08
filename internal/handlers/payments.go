package handlers

import (
	"database/sql"
	"net/http"

	"go-payment-app/internal/models"
	"go-payment-app/internal/robokassa"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreatePayment(db *sql.DB, robokassaClient *robokassa.RobokassaClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreatePaymentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
			return
		}

		var userExists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", req.ClientID).Scan(&userExists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		if !userExists {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "User not found"})
			return
		}

		var service models.Service
		err = db.QueryRow("SELECT id, executor_id, title, full_price, prepay_percent FROM services WHERE id = $1",
			req.ServiceID).Scan(&service.ID, &service.ExecutorID, &service.Title, &service.FullPrice, &service.PrepayPercent)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Service not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		paymentID := uuid.New().String()
		robokassaID := uuid.New().String()

		insertQuery := `INSERT INTO payments (id, client_id, service_id, amount, payment_type, status, robokassa_id) 
                       VALUES ($1, $2, $3, $4, $5, $6, $7) 
                       RETURNING id, client_id, service_id, amount, payment_type, status, robokassa_id, created_at`

		var payment models.Payment
		err = db.QueryRow(insertQuery, paymentID, req.ClientID, req.ServiceID, req.Amount,
			req.PaymentType, "pending", robokassaID).Scan(
			&payment.ID, &payment.ClientID, &payment.ServiceID, &payment.Amount,
			&payment.PaymentType, &payment.Status, &payment.RobokassaID, &payment.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Message: "Payment created successfully",
			Data:    payment,
		})
	}
}

func InitiateRobokassaPayment(db *sql.DB, robokassaClient *robokassa.RobokassaClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.RobokassaPaymentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
			return
		}

		var userExists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", req.ClientID).Scan(&userExists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		if !userExists {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "User not found"})
			return
		}

		var service models.Service
		err = db.QueryRow("SELECT id, title FROM services WHERE id = $1", req.ServiceID).Scan(&service.ID, &service.Title)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Service not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		paymentID := uuid.New().String()
		robokassaID := uuid.New().String()

		_, err = db.Exec(`INSERT INTO payments (id, client_id, service_id, amount, payment_type, status, robokassa_id) 
                         VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			paymentID, req.ClientID, req.ServiceID, req.Amount, "robokassa", "initiated", robokassaID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		description := "Payment for service: " + service.Title
		paymentURL := robokassaClient.GeneratePaymentURL(robokassaID, req.Amount, description)

		c.JSON(http.StatusOK, models.SuccessResponse{
			Message: "Payment initiated successfully",
			Data: map[string]string{
				"payment_url":  paymentURL,
				"payment_id":   paymentID,
				"robokassa_id": robokassaID,
			},
		})
	}
}

func RobokassaResultHandler(db *sql.DB, robokassaClient *robokassa.RobokassaClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		params := make(map[string]string)
		for k, v := range c.Request.URL.Query() {
			if len(v) > 0 {
				params[k] = v[0]
			}
		}

		if !robokassaClient.ValidateResult(params) {
			c.String(http.StatusBadRequest, "BAD SIGNATURE")
			return
		}

		outSum := params["OutSum"]
		invId := params["InvId"]

		_, err := db.Exec("UPDATE payments SET status = $1, amount = $2 WHERE robokassa_id = $3",
			"completed", outSum, invId)
		if err != nil {
			c.String(http.StatusInternalServerError, "ERROR")
			return
		}

		c.String(http.StatusOK, "OK"+invId)
	}
}

func RobokassaSuccessHandler(db *sql.DB, robokassaClient *robokassa.RobokassaClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		params := make(map[string]string)
		for k, v := range c.Request.URL.Query() {
			if len(v) > 0 {
				params[k] = v[0]
			}
		}

		if !robokassaClient.ValidateSuccess(params) {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid signature"})
			return
		}

		invId := params["InvId"]
		var payment models.Payment
		err := db.QueryRow(`SELECT id, client_id, service_id, amount, payment_type, status, robokassa_id, created_at 
                          FROM payments WHERE robokassa_id = $1`, invId).Scan(
			&payment.ID, &payment.ClientID, &payment.ServiceID, &payment.Amount,
			&payment.PaymentType, &payment.Status, &payment.RobokassaID, &payment.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Payment not found"})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Message: "Payment completed successfully",
			Data:    payment,
		})
	}
}

func GetPayment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var payment models.Payment
		query := `SELECT id, client_id, service_id, amount, payment_type, status, robokassa_id, created_at 
                 FROM payments WHERE id = $1`
		err := db.QueryRow(query, id).Scan(
			&payment.ID, &payment.ClientID, &payment.ServiceID, &payment.Amount,
			&payment.PaymentType, &payment.Status, &payment.RobokassaID, &payment.CreatedAt,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Payment not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{Data: payment})
	}
}
