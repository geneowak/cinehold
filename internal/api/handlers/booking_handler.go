package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/geneowak/cinehold/internal/api/middleware"
	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type BookingHandler struct {
	DB       database.Querier
	Pool     database.TxBeginner
	Validate *validator.Validator
}

func (h *BookingHandler) Reserve(w http.ResponseWriter, r *http.Request) {
	type reserveSeatRequest struct {
		Seat       string `json:"seat" validate:"required,is_valid_seat"`
		ShowTimeId string `json:"show_time_id" validate:"required,uuid_rfc4122"`
	}

	var req reserveSeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	ShowTimeId, _ := uuid.Parse(req.ShowTimeId)

	results, err := h.DB.GetShowTimeDetails(r.Context(), ShowTimeId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Show time not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching show time details", err)
		return
	}
	showTime := results.ShowTime
	if showTime.EndDate.Before(time.Now().UTC()) {
		response.Error(w, http.StatusBadRequest, "Show time has already ended", err)
		return
	}

	if !validateSeatNo(req.Seat, results.Cinema) {
		response.ValidationErrors(w, map[string][]string{
			"seat": {"Seat number does not exist in show time cinema"},
		})
		return
	}

	userId, _ := middleware.GetUserIdFromContext(r.Context())

	existingBooking, err := h.DB.GetReservationBySeatNo(r.Context(), database.GetReservationBySeatNoParams{
		ShowTimeID: showTime.ID,
		SeatNo:     req.Seat,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusInternalServerError, "Failed to validate reservation", err)
			return
		}
	} else {
		if existingBooking.Status == "booked" {
			response.ValidationErrors(w, map[string][]string{
				"seat": {"Seat number has already been booked"},
			})
			return
		}
		if existingBooking.ReservedAt != nil && time.Since(*existingBooking.ReservedAt) < 10*time.Minute {
			response.ValidationErrors(w, map[string][]string{
				"seat": {"Seat number is currently reserved."},
			})
			return
		}

		updatedReservation, err := h.DB.UpdateReservation(r.Context(), database.UpdateReservationParams{
			ShowTimeID: showTime.ID,
			UserID:     userId,
			SeatNo:     req.Seat,
		})
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Error updating seat reservation", err)
			return
		}

		response.JSON(w, http.StatusCreated, updatedReservation)
		return
	}

	seatReserved, err := h.DB.CreateReservation(r.Context(), database.CreateReservationParams{
		ShowTimeID: showTime.ID,
		UserID:     userId,
		SeatNo:     req.Seat,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error researving seat number", err)
		return
	}

	response.JSON(w, http.StatusCreated, seatReserved)
}

func (h *BookingHandler) Book(w http.ResponseWriter, r *http.Request) {
	type seatBookingRequest struct {
		SeatReservations []string `json:"seat_reservations" validate:"required,dive,uuid_rfc4122"`
	}

	var req seatBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	userId, _ := middleware.GetUserIdFromContext(r.Context())

	errorMsgs := map[string][]string{}
	for i, id := range req.SeatReservations {
		bookingId, _ := uuid.Parse(id)
		_, err := h.DB.GetUserBookingById(r.Context(), database.GetUserBookingByIdParams{
			ID:     bookingId,
			Status: "available",
			UserID: userId,
		})
		if err != nil {
			field := fmt.Sprintf("seat_reservations[%v]", i)
			if errors.Is(err, pgx.ErrNoRows) {
				errorMsgs[field] = append(errorMsgs[field], "Seat Reservation not found.")
			} else {
				errorMsgs[field] = append(errorMsgs[field], "Error checking seat reservation.")
			}
		}
	}
	if len(errorMsgs) > 0 {
		response.ValidationErrors(w, errorMsgs)
		return
	}

	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error creating reservation", err)
		return
	}
	defer tx.Rollback(context.WithoutCancel(r.Context()))

	q := database.New(tx)

	res := []database.Reservation{}
	for i, stringId := range req.SeatReservations {
		reservationId, _ := uuid.Parse(stringId)
		reservation, err := q.MarkReservationBooked(r.Context(), database.MarkReservationBookedParams{
			ID:     reservationId,
			UserID: userId,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				field := fmt.Sprintf("seat_reservations[%v]", i)
				errorMsgs[field] = append(errorMsgs[field], "Seat Reservation not found.")
				continue
			}
			response.Error(w, http.StatusInternalServerError, "Error creating reservation", err)
			return
		}
		res = append(res, reservation)
	}

	if len(errorMsgs) > 0 {
		response.ValidationErrors(w, errorMsgs)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		response.Error(w, http.StatusInternalServerError, "Error creating reservation", err)
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	userId, _ := middleware.GetUserIdFromContext(r.Context())

	bookings, err := h.DB.GetUserBookings(r.Context(), userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.JSON(w, http.StatusNotFound, "No bookings at the moment")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching bookings", err)
		return
	}

	response.JSON(w, http.StatusOK, bookings)
}

func (h *BookingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("reservationId")
	reservationId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid reservation Id", err)
		return
	}
	userId, _ := middleware.GetUserIdFromContext(r.Context())
	reservation, err := h.DB.GetUserBookingById(r.Context(), database.GetUserBookingByIdParams{
		ID:     reservationId,
		UserID: userId,
		Status: "booked",
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Booking not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching booking", err)
		return
	}

	err = h.DB.DeleteUserBooking(r.Context(), database.DeleteUserBookingParams{
		ID:     reservation.ID,
		UserID: userId,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error deleting booking", err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func validateSeatNo(seat string, cinema database.Cinema) bool {
	vals := strings.Split(seat, ":")
	seatRow := vals[0]
	seatNo, _ := strconv.Atoi(vals[1])
	for _, row := range cinema.SeatMap.Rows {
		if !strings.EqualFold(row.Row, seatRow) {
			continue
		}
		for _, seats := range row.Seats {
			if seats.Number == seatNo {
				return true
			}
		}
		return false
	}
	return false
}
