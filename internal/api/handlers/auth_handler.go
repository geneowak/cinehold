package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/auth"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/jackc/pgx/v5"
)

type AuthHandler struct {
	DB        database.Querier
	Validate  *validator.Validator
	JwtSecret string
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	type createUserRequest struct {
		Email    string `json:"email" validate:"required,email,is_unique_email"`
		Password string `json:"password" validate:"required,alphanum,min=5"`
	}

	var params createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		response.JsonDecodeError(w, err)
		return
	}
	if err := h.Validate.Struct(params); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	hash, err := auth.HashPassword(params.Password)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to hash password", err)
		return
	}
	user, err := h.DB.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hash,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error creating user", err)
		return
	}
	response.JSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	type loginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,alphanum,min=5"`
	}

	var params loginRequest
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(params); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	user, err := h.DB.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Incorrect email or password", err)
		return
	}

	if matches, err := auth.CheckPasswordHash(params.Password, user.HashedPassword); err != nil || !matches {
		response.Error(w, http.StatusBadRequest, "Incorrect email or password", err)
		return
	}

	refreshToken, err := h.DB.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour), // token valid for 7 days
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error creating refresh token", err)
		return
	}
	jwtToken, err := auth.MakeJWT(user.ID, h.JwtSecret, time.Hour) // jwt only valid for 1 hour
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error creating JWT token", err)
		return
	}
	type loginResponse struct {
		database.User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	response.JSON(w, http.StatusOK, loginResponse{
		User:         user,
		Token:        jwtToken,
		RefreshToken: refreshToken.Token,
	})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Couldn't find refresh token", err)
		return
	}

	refreshToken, err := h.DB.GetRefreshToken(r.Context(), token)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusUnauthorized, "Invalid refresh token", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching refresh token", err)
		return
	}

	if refreshToken.RevokedAt != nil {
		response.Error(w, http.StatusUnauthorized, "Refresh token has already been revoked", nil)
		return
	}

	if refreshToken.ExpiresAt.Before(time.Now().UTC()) {
		response.Error(w, http.StatusUnauthorized, "Refresh token has already expired", nil)
		return
	}

	jwtToken, err := auth.MakeJWT(refreshToken.UserID, h.JwtSecret, time.Hour)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error refreshing token", err)
		return
	}

	type refreshResponse struct {
		Token string `json:"token"`
	}

	response.JSON(w, http.StatusOK, refreshResponse{Token: jwtToken})
}

func (h *AuthHandler) RevokeToken(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Couldn't find refresh token", err)
		return
	}

	refreshToken, err := h.DB.GetRefreshToken(r.Context(), token)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusUnauthorized, "Invalid refresh token", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching refresh token", err)
		return
	}

	if refreshToken.RevokedAt != nil {
		response.Error(w, http.StatusUnauthorized, "Refresh token has already been revoked", nil)
		return
	}

	err = h.DB.RevokeRefreshToken(r.Context(), refreshToken.Token)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error refreshing token", err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}
