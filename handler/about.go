package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/view/about"
)

type AboutHandler struct{}

func (a AboutHandler) HandleAboutShow(c echo.Context) error {
	return render(c, about.Show())
}
