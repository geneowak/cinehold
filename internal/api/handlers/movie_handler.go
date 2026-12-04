package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/geneowak/cinehold/internal/api/middleware"
	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type MovieHandler struct {
	DB       database.Querier
	Validate *validator.Validator
}

func (h *MovieHandler) Create(w http.ResponseWriter, r *http.Request) {
	type createMovieRequest struct {
		Name            string   `json:"name" validate:"required,min=3"`
		Description     string   `json:"description" validate:"required,min=10"`
		DurationInMins  int      `json:"duration_in_mins" validate:"required,number"`
		TrailerUrl      string   `json:"trailer_url" validate:"required,url"`
		Genre           []string `json:"genre" validate:"required,min=1,dive,required"`
		PgRating        string   `json:"pg_rating" validate:"required,min=2"`
		ExperienceTypes []string `json:"experience_types" validate:"required,min=1,dive,required"`
	}

	var req createMovieRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	movie, err := h.DB.CreateMovie(r.Context(), database.CreateMovieParams{
		Name:            req.Name,
		Description:     req.Description,
		DurationInMins:  int32(req.DurationInMins),
		TrailerUrl:      req.TrailerUrl,
		Genre:           req.Genre,
		PgRating:        req.PgRating,
		ExperienceTypes: req.ExperienceTypes,
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error saving movie details.", err)
		return
	}

	response.JSON(w, http.StatusCreated, movie)
}

func (h *MovieHandler) List(w http.ResponseWriter, r *http.Request) {
	params := database.GetShowingMoviesParams{}

	if genreParam := r.URL.Query().Get("genre"); genreParam != "" {
		params.Genre = &genreParam
	}

	if timeParam := r.URL.Query().Get("time"); timeParam != "" {
		timeQuery, err := time.Parse("15:00", timeParam)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid time param", err)
			return
		}
		params.Time = &timeQuery
	}

	if dateParam := r.URL.Query().Get("date"); dateParam != "" {
		dateQuery, err := time.Parse("2006-01-02", dateParam)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid date query param", err)
			return
		}
		params.Date = &dateQuery
	}

	movies, err := h.DB.GetShowingMovies(r.Context(), params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "No showing movies at the moment", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching movies", err)
		return
	}

	response.JSON(w, http.StatusOK, movies)
}

func (h *MovieHandler) Show(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("movieId")
	movieId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid movie id", err)
		return
	}

	movie, err := h.DB.GetMovieDetails(r.Context(), movieId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Movie not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "error fetching movie details", err)
		return
	}

	response := struct {
		database.GetMovieDetailsRow
		ShowTimes json.RawMessage `json:"show_times"`
	}{
		GetMovieDetailsRow: movie,
		ShowTimes:          movie.ShowTimes,
	}

	response.JSON(w, http.StatusOK, response)
}

func (h *MovieHandler) Update(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("movieId")
	movieId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Invalid movie id", err)
		return
	}

	type updateMovieRequest struct {
		Name            string   `json:"name" validate:"required,min=3"`
		Description     string   `json:"description" validate:"required,min=10"`
		DurationInMins  int      `json:"duration_in_mins" validate:"required,number"`
		TrailerUrl      string   `json:"trailer_url" validate:"required,url"`
		Genre           []string `json:"genre" validate:"required,min=1,dive,required"`
		PgRating        string   `json:"pg_rating" validate:"required,min=2"`
		ExperienceTypes []string `json:"experience_types" validate:"required,min=1,dive,required"`
	}

	var req updateMovieRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err = h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	movieCurrentShowTimes, err := h.DB.GetMovieOngoingShowtimes(r.Context(), database.GetMovieOngoingShowtimesParams{
		ID:      movieId,
		EndDate: time.Now(),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Movie not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error saving checking movie showtimes", err)
		return
	}
	var currentShowTimes []json.RawMessage
	_ = json.Unmarshal(movieCurrentShowTimes.ShowTimes, &currentShowTimes)
	if len(currentShowTimes) > 0 {
		response.Error(w, http.StatusBadRequest, "Cannot edit a movie with running showtimes", errors.New("Movie has running show times"))
		return
	}

	updatedMovie, err := h.DB.UpdateMovieDetails(r.Context(), database.UpdateMovieDetailsParams{
		Name:            req.Name,
		Description:     req.Description,
		DurationInMins:  int32(req.DurationInMins),
		TrailerUrl:      req.TrailerUrl,
		Genre:           req.Genre,
		PgRating:        req.PgRating,
		ExperienceTypes: req.ExperienceTypes,
		ID:              movieId,
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error saving movie details", err)
		return
	}

	response.JSON(w, http.StatusOK, updatedMovie)
}

func (h *MovieHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("movieId")
	movieId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid movie id", err)
		return
	}

	movieCurrentShowTimes, err := h.DB.GetMovieOngoingShowtimes(r.Context(), database.GetMovieOngoingShowtimesParams{
		ID:      movieId,
		EndDate: time.Now(),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Movie not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error saving checking movie showtimes", err)
		return
	}
	var currentShowTimes []json.RawMessage
	_ = json.Unmarshal(movieCurrentShowTimes.ShowTimes, &currentShowTimes)
	if len(currentShowTimes) > 0 {
		response.Error(w, http.StatusBadRequest, "Cannot delete a movie with running showtimes", errors.New("Movie has running show times"))
		return
	}

	err = h.DB.DeleteMovie(r.Context(), movieId)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error deleting movie", err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *MovieHandler) CreateShowTime(w http.ResponseWriter, r *http.Request) {
	paramId := r.PathValue("movieId")
	movieId, err := uuid.Parse(paramId)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid movie id.", err)
		return
	}
	if exists, err := h.DB.CheckMovieById(r.Context(), movieId); err != nil || !exists {
		response.Error(w, http.StatusBadRequest, "Invalid movie id.", err)
		return
	}

	type createMovieShowTimeRequest struct {
		StartTime      string  `json:"start_time" validate:"required,datetime=15:04"`
		Price          float32 `json:"price" validate:"required,number,gt=0"`
		Description    string  `json:"description" validate:"required"`
		PriceCurrency  string  `json:"price_currency" validate:"required,iso4217"`
		CinemaID       string  `json:"cinema_id" validate:"required,uuid_rfc4122,cinema_exists"`
		ExperienceType string  `json:"experience_type" validate:"required"`
		StartDate      string  `json:"start_date" validate:"required,datetime=2006-01-02"`
		EndDate        string  `json:"end_date" validate:"required,datetime=2006-01-02,gtecsfield=StartDate"`
	}

	var req createMovieShowTimeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JsonDecodeError(w, err)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		h.Validate.HandleErrors(w, err)
		return
	}

	startTime, _ := time.Parse("15:04", req.StartTime)
	cinemaId, _ := uuid.Parse(req.CinemaID)
	startDate, _ := time.Parse("2006-01-02", req.StartDate)
	endDate, _ := time.Parse("2006-01-02", req.EndDate)

	showTime, err := h.DB.CreateShowTime(r.Context(), database.CreateShowTimeParams{
		StartTime:      startTime,
		Price:          int32(req.Price),
		MovieID:        movieId,
		CinemaID:       cinemaId,
		ExperienceType: req.ExperienceType,
		StartDate:      startDate,
		EndDate:        endDate,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create movie show time", err)
		return
	}

	response.JSON(w, http.StatusCreated, showTime)
}

func (h *MovieHandler) ShowTimeDetails(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("showTimeId")
	showTimeId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid show time id", err)
		return
	}

	userId, _ := middleware.GetUserIdFromContext(r.Context())
	authUser, err := h.DB.GetUserById(r.Context(), userId)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error validating user", err)
		return
	}

	details, err := h.DB.GetShowTimeDetails(r.Context(), showTimeId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "Show time not found", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error fetching show time details", err)
		return
	}

	if !authUser.IsAdmin {
		type userResponse struct {
			database.ShowTime
			Cinema database.Cinema `json:"cinema"`
		}
		response.JSON(w, http.StatusOK, userResponse{details.ShowTime, details.Cinema})
		return
	}

	showTime := details.ShowTime
	cinema := details.Cinema

	bookings, err := h.DB.GetShowTimeReservations(r.Context(), database.GetShowTimeReservationsParams{
		ShowTimeID: showTime.ID,
		Status:     "booked",
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, http.StatusInternalServerError, "Error fetching show time bookings", err)
		return
	}

	type adminResponse struct {
		database.ShowTime
		Cinema          database.Cinema `json:"cinema"`
		CinemaCapacity  int             `json:"cinema_capacity"`
		CurrentBookings int             `json:"current_bookings"`
		CurrentRevenue  int             `json:"current_revenue"`
	}

	response.JSON(w, http.StatusOK, adminResponse{
		ShowTime:        showTime,
		Cinema:          cinema,
		CinemaCapacity:  cinema.SeatMap.TotalSeats,
		CurrentBookings: len(bookings),
		CurrentRevenue:  len(bookings) * int(showTime.Price),
	})
}

func (h *MovieHandler) ShowTimeBookedSeats(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("showTimeId")
	showTimeId, err := uuid.Parse(idParam)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid show time id", err)
		return
	}

	timeLimit := time.Now().Add(-10 * time.Minute)
	bookedSeats, err := h.DB.GetShowTimeBookedSeats(r.Context(), database.GetShowTimeBookedSeatsParams{
		ShowTimeID: showTimeId,
		ReservedAt: &timeLimit,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error fetching booked seats", err)
		return
	}

	response.JSON(w, http.StatusOK, bookedSeats)
}

func (h *MovieHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	movies, err := h.DB.GetAllMovies(r.Context())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "No movies found.", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to fetch movie details.", err)
		return
	}

	response.JSON(w, http.StatusOK, movies)
}

func (h *MovieHandler) UpdateUserAdminStatus(w http.ResponseWriter, r *http.Request) {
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
