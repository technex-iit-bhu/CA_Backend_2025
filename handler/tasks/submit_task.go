package tasks

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/utils"
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func SubmitTask(c *fiber.Ctx) error {
	username, statusCode, err := utils.ExtractBearerUsername(c)
	if err != nil {
		return c.Status(statusCode).JSON(fiber.Map{"message": err.Error()})
	}

	taskSubmission := new(models.TaskSubmission)
	if err := c.BodyParser(taskSubmission); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to parse JSON Body",
		})
	}

	taskSubmission.Task = strings.TrimSpace(taskSubmission.Task)
	taskSubmission.DriveLink = strings.TrimSpace(taskSubmission.DriveLink)
	taskSubmission.ImageUrl = strings.TrimSpace(taskSubmission.ImageUrl)

	if taskSubmission.Task == "" {
		return c.Status(400).JSON(fiber.Map{
			"message": "Task ID is required",
		})
	}

	if taskSubmission.DriveLink == "" {
		return c.Status(400).JSON(fiber.Map{
			"message": "Drive link is required",
		})
	}

	// Validate Drive link format
	if !utils.IsValidDriveLink(taskSubmission.DriveLink) {
		return c.Status(400).JSON(fiber.Map{
			"message": "Use a Google Drive or Google Docs link for proof.",
		})
	}

	now := time.Now()
	taskSubmission.User = username
	taskSubmission.Username = username
	taskSubmission.Timestamp = now
	taskSubmission.UpdatedAt = now
	taskSubmission.Verified = false
	taskSubmission.AdminComment = ""
	taskSubmission.Version = 1

	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	collection := db.Collection("task_submissions")

	ctx := context.Background()
	existingSubmission := new(models.TaskSubmission)
	err = collection.FindOne(ctx, bson.M{
		"user": username,
		"task": taskSubmission.Task,
	}).Decode(existingSubmission)

	if err == nil {
		if existingSubmission.Verified {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"message": "This task has already been verified. No further submissions allowed.",
			})
		}

		newVersion := existingSubmission.Version + 1
		if newVersion < 1 {
			newVersion = 1
		}
		update := bson.M{
			"$set": bson.M{
				"drive_link":    taskSubmission.DriveLink,
				"username":      username,
				"verified":      false,
				"admin_comment": "",
				"image_url":     taskSubmission.ImageUrl,
				"updated_at":    now,
				"version":       newVersion,
			},
			"$unset": bson.M{
				"last_reviewed_at": "",
			},
		}

		result, err := collection.UpdateOne(
			ctx,
			bson.M{"_id": existingSubmission.ID},
			update,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   err.Error(),
				"message": "Failed to update submission",
			})
		}
		if result.MatchedCount == 0 {
			return c.Status(404).JSON(fiber.Map{
				"message": "Submission not found",
			})
		}

		return c.Status(200).JSON(fiber.Map{
			"id":         existingSubmission.ID,
			"task":       taskSubmission.Task,
			"drive_link": taskSubmission.DriveLink,
			"image_url":  taskSubmission.ImageUrl,
			"verified":   false,
			"updated_at": now,
			"message":    "Submission updated successfully",
			"version":    newVersion,
		})
	} else if err != mongo.ErrNoDocuments {
		return c.Status(500).JSON(fiber.Map{
			"message": "Database error: " + err.Error(),
		})
	}

	res, err := collection.InsertOne(ctx, taskSubmission)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to create task submission",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"id":         res.InsertedID,
		"task":       taskSubmission.Task,
		"drive_link": taskSubmission.DriveLink,
		"image_url":  taskSubmission.ImageUrl,
		"verified":   false,
		"updated_at": now,
		"message":    "Submitted successfully",
		"version":    taskSubmission.Version,
	})
}