package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/types"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CinemaHandler struct {
	DB       database.Querier
	Validate *validator.Validator
}

func (h *CinemaHandler) Create(w http.ResponseWriter, r *http.Request) {
	type createCinemaRequest struct {
		Name            string        `json:"name" validate:"required,min=3"`
		LocationId      uuid.UUID     `json:"location_id" validate:"required,uuid_rfc4122"`
		ExperienceTypes []string      `json:"experience_types" validate:"required,dive,min=1"`
		SeatMap         types.SeatMap `json:"seat_map" validate:"required"`
	}

	var req createCinemaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	cinema, err := h.DB.CreateCinema(r.Context(), database.CreateCinemaParams{
		Name:            req.Name,
		LocationID:      req.LocationId,
		ExperienceTypes: req.ExperienceTypes,
		SeatMap:         req.SeatMap,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create cinema in DB", err)
		return
	}

	response.JSON(w, http.StatusCreated, cinema)
}

func (h *CinemaHandler) Update(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("cinemaId")
	cinemaId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cinema id", err)
		return
	}

	cinemaBookings, err := h.DB.GetCinemaOngoingBookings(r.Context(), database.GetCinemaOngoingBookingsParams{
		ID:      cinemaId,
		EndDate: time.Now(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Cinema not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error checking cinema bookings.", err)
		return
	}
	var bookings []json.RawMessage
	_ = json.Unmarshal(cinemaBookings.Bookings, &bookings)
	if len(bookings) > 0 {
		response.Error(w, http.StatusBadRequest, "Cinema has on going show and so can not be edited at the moment", errors.New("Cinema is currently booked"))
		return
	}

	type updateCinemaRequest struct {
		Name            string        `json:"name" validate:"required,min=3"`
		ExperienceTypes []string      `json:"experience_types" validate:"required,dive,min=1"`
		SeatMap         types.SeatMap `json:"seat_map" validate:"required"`
	}

	var req updateCinemaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	updatedCinema, err := h.DB.UpdateCinemaDetails(r.Context(), database.UpdateCinemaDetailsParams{
		ID:              cinemaId,
		Name:            req.Name,
		ExperienceTypes: req.ExperienceTypes,
		SeatMap:         req.SeatMap,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Cinema not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error updating cinema details", err)
		return
	}

	response.JSON(w, http.StatusOK, updatedCinema)
}
