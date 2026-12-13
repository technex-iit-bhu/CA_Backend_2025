package tasks

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/utils"
	"context"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetUserSubmissions(c *fiber.Ctx) error {
	ctx := context.Background()
	usernameLower, statusCode, err := utils.ExtractBearerUsername(c)
	if err != nil {
		return c.Status(statusCode).JSON(fiber.Map{"message": err.Error()})
	}

	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Database connection error",
		})
	}

	user_submissions := make([]models.TaskSubmission, 0)

	query := bson.M{"user": usernameLower}
	cursor, err := db.Collection("task_submissions").Find(ctx, query, options.Find())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to fetch submissions",
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &user_submissions); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Error decoding submissions",
		})
	}

	return c.Status(200).JSON(user_submissions)
}