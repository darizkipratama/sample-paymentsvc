package common

import (
	"fmt"
	_ "net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
)

type (
	Route struct {
		Method     string
		Path       string
		Handler    echo.HandlerFunc
		Middleware []echo.MiddlewareFunc
	}

	Controller interface {
		Routes() []Route
	}

	CustomValidator struct {
		Validator *validator.Validate
	}

	ValidationError struct {
		Namespace string
		Field     string
		Tag       string
		Message   string
	}

	ValidationErrors []ValidationError

	UserRole string
)

const (
	Admin     UserRole = "ADMIN"
	Moderator UserRole = "MODERATOR"
	Writer    UserRole = "WRITER"
)

func (ve ValidationErrors) Error() string {
	sErrs := make([]string, len(ve))
	for i, validationError := range ve {
		sErrs[i] = validationError.Message
	}
	return strings.Join(sErrs, "\n")
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		validationErrors := err.(validator.ValidationErrors)
		var errors ValidationErrors
		for _, e := range validationErrors {
			errors = append(errors, ValidationError{
				Namespace: e.Namespace(),
				Field:     e.Field(),
				Tag:       e.Tag(),
				Message:   fmt.Sprintf("Field validation for '%s' failed on the '%s' Tag", e.Field(), e.Tag()),
			})
		}
		return errors
	}
	return nil
}

func MappingQuery(c echo.Context) (int, int, string, bool) {
	var offset = 0
	var sort bool
	var limit, _ = strconv.Atoi(os.Getenv("LIMIT"))
	var queryOffset = c.QueryParam("offset")
	var queryLimit = c.QueryParam("limit")
	var querySort = c.QueryParam("sort")
	var querySearch = c.QueryParam("search")

	if len(queryOffset) > 0 {
		offset, _ = strconv.Atoi(queryOffset)
	}

	if len(queryLimit) >= 0 {
		limit, _ = strconv.Atoi(queryLimit)
	}

	if len(queryLimit) >= 0 {
		sort, _ = strconv.ParseBool(querySort)
	}

	return offset, limit, querySearch, sort
}

type CustomTime struct {
	time.Time
}

func (t *CustomTime) UnmarshalJSON(b []byte) (err error) {
	s := strings.Trim(string(b), "\"")

	date, err := time.Parse("2006-01-02", s)
	if err != nil {
		return err
	}
	t.Time = date
	return
}
