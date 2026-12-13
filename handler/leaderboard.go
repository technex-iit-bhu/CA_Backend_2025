package handler

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/services"
	"CA_Portal_backend/utils"
	"context"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func GetLeaderboard(c *fiber.Ctx) error {
	ctx := context.Background()
	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	entries, err := services.BuildLeaderboard(ctx, db)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	search := strings.TrimSpace(strings.ToLower(c.Query("search", c.Query("q", ""))))
	if search != "" {
		filtered := make([]services.LeaderboardEntry, 0)
		for _, entry := range entries {
			if strings.Contains(strings.ToLower(entry.Name), search) ||
				strings.Contains(strings.ToLower(entry.CAID), search) ||
				strings.Contains(strings.ToLower(entry.College), search) {
				filtered = append(filtered, entry)
			}
		}
		entries = filtered
	}

	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		if limit, convErr := strconv.Atoi(limitStr); convErr == nil && limit > 0 && limit < len(entries) {
			entries = entries[:limit]
		}
	}

	return c.Status(200).JSON(entries)
}

func GetMyLeaderboardRank(c *fiber.Ctx) error {
	ctx := context.Background()
	username, statusCode, err := utils.ExtractBearerUsername(c)
	if err != nil {
		return c.Status(statusCode).JSON(fiber.Map{"message": err.Error()})
	}

	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	entries, err := services.BuildLeaderboard(ctx, db)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	for _, entry := range entries {
		if entry.Username == username {
			return c.Status(200).JSON(fiber.Map{
				"entry": entry,
				"total": len(entries),
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{"message": "User not found on leaderboard"})
}
