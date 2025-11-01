package incidenciasHanddlers

import (
	incidentesInternal "wai/estructura/internal/incidentes"
	"wai/estructura/models/incidentesModel"

	"github.com/gofiber/fiber/v2"
)

func GetIncidencias(c *fiber.Ctx) error {
	data, err := incidentesInternal.ObetenerIncidentes()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(data)
}

func PostCuadrante(c *fiber.Ctx) error {
	var inci incidentesModel.Incidente
	if err := c.BodyParser(&inci); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	data, err := incidentesInternal.CrearIncidentes(inci)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(data)
}
