package user

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/services"
	"CA_Portal_backend/utils"
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func LoginUser(c *fiber.Ctx) error {
	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to parse JSON Body",
		})
	}
	identifier := strings.TrimSpace(strings.ToLower(body.Username))
	if identifier == "" || body.Password == "" {
		return c.Status(400).JSON(fiber.Map{"message": "Username and password are required"})
	}

	ctx := context.Background()
	var result models.User
	filter := bson.M{
		"$or": []bson.M{
			{"username": identifier},
			{"email": identifier},
		},
	}
	if err = db.Collection("users").FindOne(ctx, filter).Decode(&result); err != nil {
		return c.Status(401).JSON(fiber.Map{"message": "Invalid username or password"})
	}
	if !utils.CheckPassword(body.Password, result.Password) {
		return c.Status(401).JSON(fiber.Map{"message": "Invalid username or password"})
	}

	token, err := utils.SerialiseUser(result.Username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	rank, tasksDone := services.GetUserRankAndTasks(ctx, db, result)
	return c.Status(200).JSON(fiber.Map{
		"token":   token,
		"user":    services.FormatUserPayload(result, rank, tasksDone),
		"message": "Login successful",
	})
}
