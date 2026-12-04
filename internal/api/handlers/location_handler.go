package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type LocationHandler struct {
	DB       database.Querier
	Validate *validator.Validator
}

func (h *LocationHandler) Create(w http.ResponseWriter, r *http.Request) {
	type createLocationRequest struct {
		Name         string `json:"name" validate:"required,min=3"`
		Address      string `json:"address" validate:"required,min=5"`
		GoogleMapUrl string `json:"google_map_url" validate:"required,url"`
	}

	var req createLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	location, err := h.DB.CreateLocation(r.Context(), database.CreateLocationParams{
		Name:         req.Name,
		Address:      req.Address,
		GoogleMapUrl: req.GoogleMapUrl,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create location", err)
		return
	}

	response.JSON(w, http.StatusCreated, location)
}

func (h *LocationHandler) List(w http.ResponseWriter, r *http.Request) {
	locations, err := h.DB.GetLocations(r.Context())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "No locations found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching locations", err)
		return
	}

	response.JSON(w, http.StatusOK, locations)
}

func (h *LocationHandler) Show(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("locationId")
	locationId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid location id", err)
		return
	}

	locationDetails, err := h.DB.GetLocationDetails(r.Context(), locationId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Location not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching location details", err)
		return
	}

	type locationDetailsResponse struct {
		database.GetLocationDetailsRow
		Cinemas json.RawMessage `json:"cinemas"`
	}

	response.JSON(w, http.StatusOK, locationDetailsResponse{
		locationDetails,
		locationDetails.Cinemas,
	})
}
