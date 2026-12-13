package services

import (
	"CA_Portal_backend/models"
	"context"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LeaderboardEntry struct {
	Rank           int       `json:"rank"`
	Name           string    `json:"name"`
	Username       string    `json:"-"`
	CAID           string    `json:"ca_id"`
	College        string    `json:"college"`
	Points         int       `json:"points"`
	TasksCompleted int       `json:"tasks_completed"`
	ReferralCount  int       `json:"referral_count"`
	CreatedAt      time.Time `json:"-"`
}

func GetVerifiedTaskCounts(ctx context.Context, db *mongo.Database) (map[string]int, error) {
	counts := make(map[string]int)
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "verified", Value: true}}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{{Key: "$toLower", Value: "$user"}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := db.Collection("task_submissions").Aggregate(ctx, pipeline)
	if err != nil {
		return counts, err
	}
	defer cursor.Close(ctx)

	var rows []struct {
		ID    string `bson:"_id"`
		Count int    `bson:"count"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return counts, err
	}

	for _, row := range rows {
		if row.ID != "" {
			counts[strings.ToLower(strings.TrimSpace(row.ID))] = row.Count
		}
	}
	return counts, nil
}

func BuildLeaderboard(ctx context.Context, db *mongo.Database) ([]LeaderboardEntry, error) {
	verifiedCounts, err := GetVerifiedTaskCounts(ctx, db)
	if err != nil {
		verifiedCounts = make(map[string]int)
	}

	projection := bson.D{
		{Key: "name", Value: 1},
		{Key: "username", Value: 1},
		{Key: "ca_id", Value: 1},
		{Key: "institute", Value: 1},
		{Key: "points", Value: 1},
		{Key: "referral_count", Value: 1},
		{Key: "createdAt", Value: 1},
		{Key: "completed_tasks", Value: 1},
	}

	cursor, err := db.Collection("users").Find(ctx, bson.D{}, options.Find().SetProjection(projection))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	entries := make([]LeaderboardEntry, 0, len(users))
	for _, user := range users {
		uname := strings.ToLower(strings.TrimSpace(user.Username))
		tasksDone := verifiedCounts[uname]
		if len(user.Tasks) > tasksDone {
			tasksDone = len(user.Tasks)
		}
		entries = append(entries, LeaderboardEntry{
			Name:           user.Name,
			Username:       uname,
			CAID:           user.CA_ID,
			College:        user.Institute,
			Points:         user.Points,
			TasksCompleted: tasksDone,
			ReferralCount:  user.ReferralCount,
			CreatedAt:      user.CreatedAt,
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Points != entries[j].Points {
			return entries[i].Points > entries[j].Points
		}
		if entries[i].TasksCompleted != entries[j].TasksCompleted {
			return entries[i].TasksCompleted > entries[j].TasksCompleted
		}
		if !entries[i].CreatedAt.Equal(entries[j].CreatedAt) {
			return entries[i].CreatedAt.Before(entries[j].CreatedAt)
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	for i := range entries {
		entries[i].Rank = i + 1
	}

	return entries, nil
}

func GetUserRankAndTasks(ctx context.Context, db *mongo.Database, user models.User) (int, int) {
	uname := strings.ToLower(strings.TrimSpace(user.Username))
	count, err := db.Collection("task_submissions").CountDocuments(ctx, bson.M{
		"user":     uname,
		"verified": true,
	})
	tasksDone := int(count)
	if err != nil {
		tasksDone = 0
	}
	if len(user.Tasks) > tasksDone {
		tasksDone = len(user.Tasks)
	}

	higherFilter := bson.M{
		"$or": []bson.M{
			{"points": bson.M{"$gt": user.Points}},
			{
				"points":    user.Points,
				"createdAt": bson.M{"$lt": user.CreatedAt},
			},
		},
	}
	ahead, err := db.Collection("users").CountDocuments(ctx, higherFilter)
	if err != nil {
		return 1, tasksDone
	}
	return int(ahead) + 1, tasksDone
}

func FormatUserPayload(user models.User, rank int, tasksCompleted int) fiber.Map {
	return fiber.Map{
		"id":              user.ID,
		"username":        user.Username,
		"name":            user.Name,
		"email":           user.Email,
		"phone":           user.PhoneNumber,
		"whatsapp":        user.WhatsappNumber,
		"institute":       user.Institute,
		"college":         user.Institute,
		"branch":          user.Branch,
		"year":            user.Year,
		"city":            user.City,
		"postal":          user.Postal_address,
		"pin":             user.Pin_code,
		"ca_id":           user.CA_ID,
		"referral_code":   user.ReferralCode,
		"points":          user.Points,
		"rank":            rank,
		"tasks_completed": tasksCompleted,
		"referral_count":  user.ReferralCount,
		"joinedAt":        user.CreatedAt,
		"why_choose_you":  user.WhyChooseYou,
		"were_ca":         user.WereCA,
	}
}
