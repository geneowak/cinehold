package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/geneowak/cinehold/internal/api/middleware"
	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UserHandler struct {
	DB       database.Querier
	Validate *validator.Validator
}

func (h *UserHandler) UpdateAdminStatus(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("userId")
	userId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid user id", err)
		return
	}

	signedInId, _ := middleware.GetUserIdFromContext(r.Context())
	if signedInId == userId {
		response.Error(w, http.StatusBadRequest, "You cannot update your own admin status", nil)
		return
	}

	type updateAdminStatusRequest struct {
		IsAdmin *bool `json:"is_admin" validate:"required"`
	}

	var req updateAdminStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	updatedUser, err := h.DB.UpdateUserAdminStatus(r.Context(), database.UpdateUserAdminStatusParams{
		ID:      userId,
		IsAdmin: *req.IsAdmin,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "User not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error updating user admin status", err)
		return
	}

	response.JSON(w, http.StatusOK, updatedUser)
}
