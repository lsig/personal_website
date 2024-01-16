package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/view/contact"
)

type ContactHandler struct{}

func (cont ContactHandler) HandleContactShow(c echo.Context) error {
	return render(c, contact.Show())
}
