package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/auth"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/google/uuid"
)

type Auth struct {
	JwtSecret string
	DB        database.Querier
}

func NewAuth(db database.Querier, jwtSecret string) *Auth {
	return &Auth{
		DB:        db,
		JwtSecret: jwtSecret,
	}
}

func (a *Auth) Apply(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, err := auth.GetBearerToken(r.Header)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}
		userId, err := auth.ValidateJWT(token, a.JwtSecret)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}
		if exists, err := a.DB.CheckUserId(r.Context(), userId); err != nil || !exists {
			response.Error(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}

		ctx := context.WithValue(r.Context(), "user_id", userId)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

type AdminAuth struct {
	JwtSecret string
	DB        database.Querier
}

func NewAdminAuth(db database.Querier, jwtSecret string) *AdminAuth {
	return &AdminAuth{
		DB:        db,
		JwtSecret: jwtSecret,
	}
}

func (a *AdminAuth) Apply(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, err := auth.GetBearerToken(r.Header)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}
		userId, err := auth.ValidateJWT(token, a.JwtSecret)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}
		user, err := a.DB.GetUserById(r.Context(), userId)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}
		if !user.IsAdmin {
			response.Error(w, http.StatusForbidden, "You don't have permissions to perform this action", fmt.Errorf("User not admin"))
			return
		}
		ctx := context.WithValue(r.Context(), "user_id", userId)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func GetUserIdFromContext(ctx context.Context) (uuid.UUID, error) {
	val := ctx.Value("user_id")
	if val == nil {
		return uuid.Nil, errors.New("User ID not found in context")
	}

	id, ok := val.(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("ID value not of type uuid.UUID")
	}

	return id, nil
}
