package api

import (
	"strconv"
	user "wai/estructura/internal/user"
	"wai/estructura/models/UserModel"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

/* ---------- jwt helpers ---------- */
func Login(c *fiber.Ctx) error {

	var body UserModel.LoginInput
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}
	ss, err := user.Login(body)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"token": ss})
}

func Register(c *fiber.Ctx) error {
	var body UserModel.LoginInput
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}
	id, err := user.CrearUsuario(body.Email, body.Nombre_completo, body.Password, body.Id_rol)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func Listusuarios(c *fiber.Ctx) error {
	usuarios, err := user.TodosUsuarios()
	if err != nil {
		return err
	}

	var salida []fiber.Map
	for _, u := range usuarios {
		salida = append(salida, fiber.Map{
			"id":              u.Id,
			"email":           u.Email,
			"nombre_completo": u.Nombre_completo,
			"id_rol":          u.Id_rol,
		})
	}

	return c.JSON(salida)
}

func EliminarUsuario(c *fiber.Ctx) error {
	id := c.Params("id")
	idINT, err := strconv.Atoi(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id must be an integer"})
	}
	err = user.EliminarUsuario(idINT)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"message": "usuario eliminado"})
}
