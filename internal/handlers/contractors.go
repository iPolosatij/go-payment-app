package handlers

import (
	"database/sql"
	"net/http"

	"go-payment-app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateContractor(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateContractorRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
			return
		}

		var existingContractor models.Contractor
		query := `SELECT id FROM contractors WHERE email = $1 OR telephone = $2 OR nick = $3`
		err := db.QueryRow(query, req.Email, req.Telephone, req.Nick).Scan(
			&existingContractor.ID,
		)

		if err == nil {
			c.JSON(http.StatusConflict, models.ErrorResponse{Error: "Contractor with such email, telephone or nick already exists"})
			return
		} else if err != sql.ErrNoRows {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		contractorID := uuid.New().String()
		insertQuery := `INSERT INTO contractors (id, email, telephone, nick, password, full_name, profession, birth_date) 
                       VALUES ($1, $2, $3, $4, $5, $6, $7, $8) 
                       RETURNING id, email, telephone, nick, full_name, profession, birth_date, created_at`

		var contractor models.Contractor
		err = db.QueryRow(insertQuery, contractorID, req.Email, req.Telephone, req.Nick,
			req.Password, req.FullName, req.Profession, req.BirthDate).Scan(
			&contractor.ID, &contractor.Email, &contractor.Telephone, &contractor.Nick,
			&contractor.FullName, &contractor.Profession, &contractor.BirthDate, &contractor.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Message: "Contractor created successfully",
			Data:    contractor,
		})
	}
}

func GetContractor(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var contractor models.Contractor
		query := `SELECT id, email, telephone, nick, full_name, profession, birth_date, created_at 
                 FROM contractors WHERE id = $1`
		err := db.QueryRow(query, id).Scan(
			&contractor.ID, &contractor.Email, &contractor.Telephone, &contractor.Nick,
			&contractor.FullName, &contractor.Profession, &contractor.BirthDate, &contractor.CreatedAt,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Contractor not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{Data: contractor})
	}
}
