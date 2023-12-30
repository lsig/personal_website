package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/view/projects"
)

type ProjectHandler struct{}

func (p ProjectHandler) HandleProjectShow(c echo.Context) error {
	return render(c, projects.Show())
}
