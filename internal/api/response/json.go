package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

func Error(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}
	if code > 499 {
		log.Printf("Responding with 5XX error: %s", msg)
	}
	type errorResponse struct {
		Error string `json:"error"`
	}
	JSON(w, code, errorResponse{
		Error: msg,
	})
}

func JSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Add("Content-Type", "application/json")
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(code)
	w.Write(data)
}

func ValidationErrors(w http.ResponseWriter, errorsMap map[string][]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)

	json.NewEncoder(w).Encode(map[string]any{
		"message": "There were some validation errors",
		"errors":  errorsMap,
	})
}

func JsonDecodeError(w http.ResponseWriter, err error) {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		msg := fmt.Sprintf("Invalid field %s: Expected type %s, but got %s", typeErr.Field, typeErr.Type.String(), typeErr.Value)
		ValidationErrors(w, map[string][]string{
			typeErr.Field: {msg},
		})
		return
	}
	Error(w, http.StatusBadRequest, "Invalid request body", err)
}
