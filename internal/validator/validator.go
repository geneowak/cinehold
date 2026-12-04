package validator

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/geneowak/cinehold/internal/api/response"
	"github.com/geneowak/cinehold/internal/database"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Validator struct {
	Validate *validator.Validate
	DB       database.Querier
}

func New(db database.Querier) *Validator {
	v := &Validator{
		Validate: validator.New(validator.WithRequiredStructEnabled()),
		DB:       db,
	}

	// Update the validator to return the json field name instead of the struct name
	v.Validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom validators
	v.Validate.RegisterValidation("cinema_exists", v.validateCinemaId)
	v.Validate.RegisterValidation("is_unique_email", v.isUniqueEmail)
	v.Validate.RegisterValidation("is_valid_seat", isValidSeat)

	return v
}

func (v *Validator) Struct(s interface{}) error {
	return v.Validate.Struct(s)
}

func (v *Validator) HandleErrors(w http.ResponseWriter, err error) {
	validationErrs, ok := err.(validator.ValidationErrors)
	if !ok {
		response.Error(w, http.StatusInternalServerError, "Internal Server Error", err)
		return
	}

	errorsMap := make(map[string][]string)
	for _, e := range validationErrs {
		field := e.Field()
		msg := getErrorMsg(e)

		if _, ok := errorsMap[field]; !ok {
			errorsMap[field] = []string{}
		}
		errorsMap[field] = append(errorsMap[field], msg)
	}

	response.ValidationErrors(w, errorsMap)
}

func (v *Validator) validateCinemaId(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	id, err := uuid.Parse(val)
	if err != nil {
		return false
	}
	exists, err := v.DB.CheckCinemaById(context.Background(), id)
	if err != nil {
		return false
	}
	return exists
}

func (v *Validator) isUniqueEmail(fl validator.FieldLevel) bool {
	email := fl.Field().String()
	exists, err := v.DB.CheckUserEmail(context.Background(), email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true
		}
		return false
	}
	return !exists
}

func isValidSeat(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	elements := strings.Split(val, ":")
	if len(elements) != 2 {
		return false
	}
	if _, err := strconv.Atoi(elements[1]); err != nil {
		return false
	}
	return true
}

func getErrorMsg(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("The %s field is required", err.Field())
	case "email":
		return fmt.Sprintf("The %s must be a valid email.", err.Field())
	case "url":
		return fmt.Sprintf("The %s must be a valid URL.", err.Field())
	case "uuid_rfc4122", "uuid":
		return fmt.Sprintf("The %s must be a valid UUID.", err.Field())
	case "datetime":
		return fmt.Sprintf("The %s must be a valid datetime of the format %s.", err.Field(), err.Param())
	case "gtfield", "gtcsfield":
		return fmt.Sprintf("The %s field must be a greater than the %s field.", err.Field(), err.Param())
	case "gtefield", "gtecsfield":
		return fmt.Sprintf("The %s field must be a greater than or equal to the %s field.", err.Field(), err.Param())
	case "min":
		switch err.Kind() {
		case reflect.Slice, reflect.Array:
			return fmt.Sprintf("The %s field must contain atleast %s items.", err.Field(), err.Param())
		case reflect.Map:
			return fmt.Sprintf("The %s field must have at least %s entries.", err.Field(), err.Param())
		default:
			return fmt.Sprintf("The %s field must be at least %s characters long.", err.Field(), err.Param())
		}
	case "max":
		switch err.Kind() {
		case reflect.Slice, reflect.Array:
			return fmt.Sprintf("The %s field must not contain more than %s items.", err.Field(), err.Param())
		case reflect.Map:
			return fmt.Sprintf("The %s field must not have more than %s entries.", err.Field(), err.Param())
		default:
			return fmt.Sprintf("The %s field must be at most %s characters long.", err.Field(), err.Param())
		}
	case "alphanum":
		return fmt.Sprintf("The %s field must be alphanumeric.", err.Field())
	case "cinema_exists":
		return fmt.Sprintf("The %s field must be a valid ID of an existing cinema.", err.Field())
	case "is_valid_seat":
		return fmt.Sprintf("The %s field is not a valid cinema seat number. Expected format is Row:SeatNo eg A:1", err.Field())
	case "is_unique_email":
		return fmt.Sprintf("The %s has already been registered.", err.Field())
	default:
		return err.Error()
	}
}
