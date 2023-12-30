package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/model"
	"github.com/lsig/personal_website/view/home"
)

type HomeHandler struct{}

func (h HomeHandler) HandleHomeShow(c echo.Context) error {
	homePage := model.Home{
		Title: "Logi's page",
	}
	return render(c, home.Show(homePage))
}
