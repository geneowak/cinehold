package api

import (
	"net/http"
	"time"

	"github.com/geneowak/cinehold/internal/api/handlers"
	"github.com/geneowak/cinehold/internal/api/middleware"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
)

type Application struct {
	DB        database.Querier
	Pool      database.TxBeginner
	Validate  *validator.Validator
	JwtSecret string
	Platform  string
}

func (app *Application) SetupServer(port string) *http.Server {
	mux := http.NewServeMux()

	// Handlers
	authH := &handlers.AuthHandler{
		DB:        app.DB,
		Validate:  app.Validate,
		JwtSecret: app.JwtSecret,
	}

	movieH := &handlers.MovieHandler{
		DB:       app.DB,
		Validate: app.Validate,
	}

	bookingH := &handlers.BookingHandler{
		DB:       app.DB,
		Pool:     app.Pool,
		Validate: app.Validate,
	}

	locationH := &handlers.LocationHandler{
		DB:       app.DB,
		Validate: app.Validate,
	}

	cinemaH := &handlers.CinemaHandler{
		DB:       app.DB,
		Validate: app.Validate,
	}

	userH := &handlers.UserHandler{
		DB:       app.DB,
		Validate: app.Validate,
	}

	// Middleware
	authMW := middleware.NewAuth(app.DB, app.JwtSecret)
	adminMW := middleware.NewAdminAuth(app.DB, app.JwtSecret)

	// Auth routes
	mux.HandleFunc("POST /api/auth/signup", authH.Signup)
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("POST /api/auth/refresh", authH.RefreshToken)
	mux.HandleFunc("POST /api/auth/revoke", authH.RevokeToken)

	// Admin routes
	mux.Handle("PUT /api/users/{userId}", adminMW.Apply(userH.UpdateAdminStatus))
	mux.Handle("POST /api/movies", adminMW.Apply(movieH.Create))
	mux.Handle("POST /api/movies/{movieId}/show-times", adminMW.Apply(movieH.CreateShowTime))
	mux.Handle("GET /api/admin/movies", adminMW.Apply(movieH.AdminList))
	mux.Handle("PUT /api/movies/{movieId}", adminMW.Apply(movieH.Update))
	mux.Handle("DELETE /api/movies/{movieId}", adminMW.Apply(movieH.Delete))

	mux.Handle("POST /api/locations", adminMW.Apply(locationH.Create))
	mux.Handle("GET /api/locations", adminMW.Apply(locationH.List))
	mux.Handle("GET /api/locations/{locationId}", adminMW.Apply(locationH.Show))

	mux.Handle("POST /api/cinemas", adminMW.Apply(cinemaH.Create))
	mux.Handle("PUT /api/cinemas/{cinemaId}", adminMW.Apply(cinemaH.Update))

	// User routes
	mux.Handle("GET /api/movies", authMW.Apply(movieH.List))
	mux.Handle("GET /api/movies/{movieId}", authMW.Apply(movieH.Show))

	mux.Handle("GET /api/show-times/{showTimeId}", authMW.Apply(movieH.ShowTimeDetails))
	mux.Handle("GET /api/show-times/{showTimeId}/booked-seats", authMW.Apply(movieH.ShowTimeBookedSeats))

	mux.Handle("POST /api/seats/reserve", authMW.Apply(bookingH.Reserve))
	mux.Handle("POST /api/seats/book", authMW.Apply(bookingH.Book))
	mux.Handle("GET /api/bookings", authMW.Apply(bookingH.List))
	mux.Handle("DELETE /api/bookings/{reservationId}", authMW.Apply(bookingH.Delete))

	return &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}
