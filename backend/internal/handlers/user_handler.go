package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type UserHandler struct {
	db *sqlx.DB
}

func NewUserHandler(db *sqlx.DB) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	currentUserID := c.GetString("user_id")

	rows, err := h.db.Query(`SELECT id, email, name FROM users WHERE id != $1 ORDER BY name`, currentUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer rows.Close()

	var users []map[string]string
	for rows.Next() {
		var id, email, name string
		if err := rows.Scan(&id, &email, &name); err != nil {
			continue
		}
		users = append(users, map[string]string{
			"id":    id,
			"email": email,
			"name":  name,
		})
	}

	if users == nil {
		users = []map[string]string{}
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}
