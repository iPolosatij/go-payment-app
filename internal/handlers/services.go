package handlers

import (
	"database/sql"
	"net/http"

	"go-payment-app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateServiceRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
			return
		}

		var contractorExists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM contractors WHERE id = $1)", req.ExecutorID).Scan(&contractorExists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		if !contractorExists {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Contractor not found"})
			return
		}

		serviceID := uuid.New().String()
		insertQuery := `INSERT INTO services (id, executor_id, title, description, full_price, prepay_percent) 
                       VALUES ($1, $2, $3, $4, $5, $6) 
                       RETURNING id, executor_id, title, description, full_price, prepay_percent, created_at`

		var service models.Service
		err = db.QueryRow(insertQuery, serviceID, req.ExecutorID, req.Title,
			req.Description, req.FullPrice, req.PrepayPercent).Scan(
			&service.ID, &service.ExecutorID, &service.Title, &service.Description,
			&service.FullPrice, &service.PrepayPercent, &service.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Message: "Service created successfully",
			Data:    service,
		})
	}
}

func GetService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var service models.Service
		query := `SELECT id, executor_id, title, description, full_price, prepay_percent, created_at 
                 FROM services WHERE id = $1`
		err := db.QueryRow(query, id).Scan(
			&service.ID, &service.ExecutorID, &service.Title, &service.Description,
			&service.FullPrice, &service.PrepayPercent, &service.CreatedAt,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Service not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{Data: service})
	}
}
