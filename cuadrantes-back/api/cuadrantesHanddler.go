package api

import (
	"strconv"
	cuandrantes "wai/estructura/internal/CuadrantesInternal"
	"wai/estructura/models/CuadranteModel"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

func PostCuadrante(c *fiber.Ctx) error {
	var cuad CuadranteModel.Cuadrante
	if err := c.BodyParser(&cuad); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	data, err := cuandrantes.CrearCuadrantes(cuad)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(data)
}

func GetCuadrantes(c *fiber.Ctx) error {

	data, err := cuandrantes.ObetenerCuadrantes()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(data)
}

func GetCuadrante(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	data, err := cuandrantes.ObtenerCuadrante(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}

func PutCuadrante(c *fiber.Ctx) error {
	id := c.Params("id")
	var cuad CuadranteModel.Cuadrante
	if err := c.BodyParser(&cuad); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	cuad.ID, _ = strconv.Atoi(id)

	data, err := cuandrantes.ActualizarCuadrantes(cuad.ID, cuad)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}

func DeleteCuadrante(c *fiber.Ctx) error {
	id := c.Params("id")
	idint, err := strconv.Atoi(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	err = cuandrantes.EliminarCuadrantes(idint)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
