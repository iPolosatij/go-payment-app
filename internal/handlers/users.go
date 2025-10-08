package handlers

import (
	"database/sql"
	"net/http"

	"go-payment-app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
			return
		}

		var existingUser models.User
		query := `SELECT id FROM users WHERE email = $1 OR telephone = $2 OR nick = $3`
		err := db.QueryRow(query, req.Email, req.Telephone, req.Nick).Scan(
			&existingUser.ID,
		)

		if err == nil {
			c.JSON(http.StatusConflict, models.ErrorResponse{Error: "User with such email, telephone or nick already exists"})
			return
		} else if err != sql.ErrNoRows {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		userID := uuid.New().String()
		insertQuery := `INSERT INTO users (id, email, telephone, nick, password, full_name, birth_date) 
                       VALUES ($1, $2, $3, $4, $5, $6, $7) 
                       RETURNING id, email, telephone, nick, full_name, birth_date, created_at`

		var user models.User
		err = db.QueryRow(insertQuery, userID, req.Email, req.Telephone, req.Nick,
			req.Password, req.FullName, req.BirthDate).Scan(
			&user.ID, &user.Email, &user.Telephone, &user.Nick,
			&user.FullName, &user.BirthDate, &user.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Message: "User created successfully",
			Data:    user,
		})
	}
}

func GetUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var user models.User
		query := `SELECT id, email, telephone, nick, full_name, birth_date, created_at 
                 FROM users WHERE id = $1`
		err := db.QueryRow(query, id).Scan(
			&user.ID, &user.Email, &user.Telephone, &user.Nick,
			&user.FullName, &user.BirthDate, &user.CreatedAt,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "User not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{Data: user})
	}
}
