package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/view/projects"
)

type ProjectsHandler struct{}

func (p ProjectsHandler) HandleProjectsShow(c echo.Context) error {
	return render(c, projects.Show())
}
