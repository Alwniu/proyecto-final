package UserInternal

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
	db "wai/estructura/database"
	"wai/estructura/models/UserModel"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func JwtRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if len(auth) < 7 || auth[:7] != "Bearer " {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing token"})
		}
		_ = godotenv.Load(".env")
		jwtSecret := []byte(os.Getenv("JWT_SECRET"))
		token, err := jwt.Parse(auth[7:], func(t *jwt.Token) (interface{}, error) { return jwtSecret, nil })
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		}
		return c.Next()
	}
}

func Login(body UserModel.LoginInput) (string, error) {
	//logica para la auth con la db.
	err := ConfirmarContrasenia(body.Email, body.Password)
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", fmt.Errorf("invalid username or password")
		}
		return "", fmt.Errorf("error checking credentials: %w", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":              body.Id,
		"email":           body.Email,
		"nombre_completo": body.Nombre_completo,
		"exp":             time.Now().Add(24 * time.Hour).Unix(),
	})
	_ = godotenv.Load(".env")
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	ss, _ := token.SignedString(jwtSecret)

	return ss, nil
}

func CrearUsuario(email, username, plainPassword string, rol int) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return 420, err
	}

	// validate email with regex
	if email == "" {
		return 0, fmt.Errorf("invalid email address")
	}
	const emailRegex = `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	ok, err := regexp.MatchString(emailRegex, email)
	if err != nil || !ok {
		return 0, fmt.Errorf("invalid email address")
	}

	if rol != 0 && rol >= 5 {
		return 69, nil
	}
	res, err := db.ExecuteQuery(
		`INSERT INTO users(email, nombre_completo, password, id_rol) VALUES (?, ?, ?, ?)`,
		email, username, string(hash), rol)
	if err != nil {
		// check for duplicate entry (common DB messages: MySQL, SQLite, Postgres)
		errMsg := err.Error()
		if strings.Contains(errMsg, "Duplicate entry") || strings.Contains(errMsg, "UNIQUE constraint failed") || strings.Contains(errMsg, "duplicate key value") {
			return 0, fmt.Errorf("este email ya existe")
		}
		return 0, err
	}
	return res.LastInsertId()
}

func ConfirmarContrasenia(email, plainPassword string) error {
	var storedHash string
	err := db.QueryRow(`SELECT password FROM users WHERE email = ?`, email).
		Scan(&storedHash)
	fmt.Println(storedHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return bcrypt.ErrMismatchedHashAndPassword // generic invalid
		}
		return err
	}
	return bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(plainPassword))
}

func TodosUsuarios() ([]UserModel.LoginInput, error) {
	rows, err := db.Query("SELECT id, email, nombre_completo,  id_rol FROM users;")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usuarios []UserModel.LoginInput

	for rows.Next() {
		var usuario UserModel.LoginInput
		if err := rows.Scan(&usuario.Id, &usuario.Email, &usuario.Nombre_completo, &usuario.Id_rol); err != nil {
			return nil, err
		}
		usuarios = append(usuarios, usuario)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return usuarios, nil
}

func EliminarUsuario(id int) error {
	res, err := db.ExecuteQuery(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("no rows affected for id %d", id)
	}

	return nil
}
