package mootapools

import (
	"github.com/labstack/echo/v4"
)

type Usecase interface {
	PostNewMutation(ctx echo.Context) error
}
