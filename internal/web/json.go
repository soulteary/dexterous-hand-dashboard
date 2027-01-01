package web

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// JSON keeps the compact response and content type expected by both API versions.
func JSON(w http.ResponseWriter, status int, value any) {
	b, err := json.Marshal(value)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(b)
}

func Decode(r *http.Request, dst interface{ Validate() error }) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return err
	}
	return dst.Validate()
}

// FieldError preserves the validation message embedded in API error responses.
func FieldError(model, field, rule string) error {
	return fmt.Errorf("Key: '%s.%s' Error:Field validation for '%s' failed on the '%s' tag", model, field, field, rule)
}

func ValidatePose(model string, pose []byte, length int) error {
	if pose == nil {
		return FieldError(model, "Pose", "required")
	}
	if len(pose) != length {
		return FieldError(model, "Pose", "len")
	}
	return nil
}
