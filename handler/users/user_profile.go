package user

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/services"
	"CA_Portal_backend/utils"
	"context"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func GetUserProfile(c *fiber.Ctx) error {
	ctx := context.Background()
	username, statusCode, err := utils.ExtractBearerUsername(c)
	if err != nil {
		return c.Status(statusCode).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Database connection error",
		})
	}

	var result models.User
	if err := db.Collection("users").FindOne(
		ctx,
		bson.D{{Key: "username", Value: username}},
	).Decode(&result); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "User not found",
		})
	}

	rank, tasksDone := services.GetUserRankAndTasks(ctx, db, result)
	return c.Status(200).JSON(fiber.Map{
		"user": services.FormatUserPayload(result, rank, tasksDone),
	})
}
