package handlers

import (
	"database/sql"

	"github.com/axlenote/axlenote-backend/internal/repository"
)

type Handler struct {
	queries *repository.Queries
	db      *sql.DB
}

func New(queries *repository.Queries, db *sql.DB) *Handler {
	return &Handler{
		queries: queries,
		db:      db,
	}
}
