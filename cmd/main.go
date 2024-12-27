package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/lsig/personal_website/handler"
)

func main() {
	app := echo.New()

	app.Use(middleware.Logger())
	app.Use(middleware.Recover())
	app.Use(middleware.Gzip())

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

	app.Logger.Fatal(app.Start(":3000"))
}
