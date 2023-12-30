package main

import (
	"github.com/labstack/echo/v4"
	"github.com/lsig/personal_website/handler"
)

func main() {
	app := echo.New()
	app.Static("/static", "static")

	baseHandler := handler.BaseHandler{}
	homeHandler := handler.HomeHandler{}
	projectHandler := handler.ProjectHandler{}
	app.GET("/", baseHandler.HandleBaseShow)
	app.GET("/home", homeHandler.HandleHomeShow)
	app.GET("/projects", projectHandler.HandleProjectShow)
	app.Start(":3000")
}
