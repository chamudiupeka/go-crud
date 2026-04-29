package handlers

import (
	"context"
	"time"

	"go-fiber-crud/database"
	"go-fiber-crud/models"

	"github.com/gofiber/fiber/v2"
)

// CREATE
func CreateUser(c *fiber.Ctx) error {
	user := new(models.User)

	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	var dob *time.Time
	if user.DOB != nil && *user.DOB != "" {
		parsed, err := time.Parse("2006-01-02", *user.DOB)
		if err != nil {
			return c.Status(400).JSON("Invalid date format")
		}
		dob = &parsed
	}

	err := database.DB.QueryRow(
		context.Background(),
		"INSERT INTO users (name, email, phone, dob, address) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		user.Name, user.Email, user.Phone, dob, user.Address,
	).Scan(&user.ID)

	if err != nil {
		return c.Status(500).JSON(err.Error())
	}

	return c.JSON(user)
}

// READ ALL
func GetUsers(c *fiber.Ctx) error {
	rows, err := database.DB.Query(
		context.Background(),
		"SELECT id, name, email, phone, dob, address FROM users",
	)
	if err != nil {
		return c.Status(500).JSON(err.Error())
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var u models.User
		var dob *time.Time

		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &dob, &u.Address)
		if err != nil {
			return c.Status(500).JSON(err.Error())
		}

		if dob != nil {
			d := dob.Format("2006-01-02")
			u.DOB = &d
		}

		users = append(users, u)
	}

	return c.JSON(users)
}

// READ ONE
func GetUser(c *fiber.Ctx) error {
	id := c.Params("id")

	var u models.User
	var dob *time.Time

	err := database.DB.QueryRow(
		context.Background(),
		"SELECT id, name, email, phone, dob, address FROM users WHERE id=$1",
		id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &dob, &u.Address)

	if err != nil {
		return c.Status(404).JSON("User not found")
	}

	if dob != nil {
		d := dob.Format("2006-01-02")
		u.DOB = &d
	}

	return c.JSON(u)
}

// UPDATE
func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	user := new(models.User)

	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	var dob *time.Time
	if user.DOB != nil && *user.DOB != "" {
		parsed, err := time.Parse("2006-01-02", *user.DOB)
		if err != nil {
			return c.Status(400).JSON("Invalid date format")
		}
		dob = &parsed
	}

	_, err := database.DB.Exec(
		context.Background(),
		"UPDATE users SET name=$1, email=$2, phone=$3, dob=$4, address=$5 WHERE id=$6",
		user.Name, user.Email, user.Phone, dob, user.Address, id,
	)

	if err != nil {
		return c.Status(500).JSON(err.Error())
	}

	return c.JSON("User updated")
}

// DELETE
func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := database.DB.Exec(
		context.Background(),
		"DELETE FROM users WHERE id=$1",
		id,
	)

	if err != nil {
		return c.Status(500).JSON(err.Error())
	}

	return c.JSON("User deleted")
}