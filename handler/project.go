package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/model"
	"github.com/lsig/personal_website/view/components"
)

type ProjectHandler struct{}

func (p ProjectHandler) HandleProjectShow(c echo.Context) error {
	stringId := c.Param("id")
	id, err := strconv.Atoi(stringId)

	if err != nil || id > len(model.Projects) {
		return c.String(http.StatusBadRequest, "Invalid ID")
	}

	project := model.Projects[id-1]

	return render(c, components.Project(project))
}
