package main

import (
	"log"
	"wai/estructura/api"
	incidenciasHanddlers "wai/estructura/api/incidencias"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Post("/login", api.Login)
	app.Post("/register", api.Register)
	app.Get("/list", api.Listusuarios)
	app.Delete("/:id", api.DeleteCuadrante)

	apiGroup := app.Group("/api")

	//cuadrantes
	apiGroup.Get("/cuadrantes", api.GetCuadrantes)
	apiGroup.Get("/cuadrantes/:id", api.GetCuadrante)
	apiGroup.Post("/cuadrantes", api.PostCuadrante)
	apiGroup.Put("/cuadrantes/:id", api.PutCuadrante)
	apiGroup.Delete("/cuadrantes/:id", api.DeleteCuadrante)

	//incidencias
	apiGroup.Get("/incidencias", incidenciasHanddlers.GetIncidencias)
	apiGroup.Post("/incidencias", incidenciasHanddlers.PostCuadrante)

	log.Fatal(app.Listen(":3000"))
}
