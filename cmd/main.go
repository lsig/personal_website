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
	aboutHandler := handler.AboutHandler{}
	projectsHandler := handler.ProjectsHandler{}
	projectHandler := handler.ProjectHandler{}
	contactHandler := handler.ContactHandler{}
	app.GET("/", baseHandler.HandleBaseShow)
	app.GET("/home", homeHandler.HandleHomeShow)
	app.GET("/about", aboutHandler.HandleAboutShow)
	app.GET("/projects", projectsHandler.HandleProjectsShow)
	app.GET("/projects/:id", projectHandler.HandleProjectShow)
	app.GET("/contact", contactHandler.HandleContactShow)
	app.Start(":3000")
}
