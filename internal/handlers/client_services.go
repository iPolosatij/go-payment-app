package handlers

import (
	"database/sql"
	"net/http"

	"go-payment-app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateClientService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			ClientID  string `json:"client_id" binding:"required"`
			ServiceID string `json:"service_id" binding:"required"`
		}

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

		var serviceExists bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM services WHERE id = $1)", req.ServiceID).Scan(&serviceExists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		if !serviceExists {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Service not found"})
			return
		}

		var existingClientService bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM client_services WHERE client_id = $1 AND service_id = $2)",
			req.ClientID, req.ServiceID).Scan(&existingClientService)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		if existingClientService {
			c.JSON(http.StatusConflict, models.ErrorResponse{Error: "Client service already exists"})
			return
		}

		clientServiceID := uuid.New().String()
		insertQuery := `INSERT INTO client_services (id, client_id, service_id) 
                       VALUES ($1, $2, $3) 
                       RETURNING id, client_id, service_id, prepaid, fully_paid, created_at`

		var clientService models.ClientService
		err = db.QueryRow(insertQuery, clientServiceID, req.ClientID, req.ServiceID).Scan(
			&clientService.ID, &clientService.ClientID, &clientService.ServiceID,
			&clientService.Prepaid, &clientService.FullyPaid, &clientService.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Message: "Client service created successfully",
			Data:    clientService,
		})
	}
}

func GetClientService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var clientService models.ClientService
		query := `SELECT id, client_id, service_id, prepaid, fully_paid, created_at 
                 FROM client_services WHERE id = $1`
		err := db.QueryRow(query, id).Scan(
			&clientService.ID, &clientService.ClientID, &clientService.ServiceID,
			&clientService.Prepaid, &clientService.FullyPaid, &clientService.CreatedAt,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Client service not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{Data: clientService})
	}
}
