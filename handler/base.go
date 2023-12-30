package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/view/base"
)

type BaseHandler struct{}

func (b BaseHandler) HandleBaseShow(c echo.Context) error {
	return render(c, base.Show())
}
