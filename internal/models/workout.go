package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type RoutePoint struct {
	Lat       float64   `bson:"lat" json:"lat"`
	Lon       float64   `bson:"lon" json:"lon"`
	Speed     float64   `bson:"speed" json:"speed"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
}

type Workout struct {
	ID                  bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID              bson.ObjectID `bson:"user_id" json:"user_id"`
	ActivityType        string        `bson:"activity_type" json:"activity_type"`
	Title               string        `bson:"title" json:"title"`
	DurationSeconds     float64       `bson:"duration_seconds" json:"duration_seconds"`
	DistanceMeters      float64       `bson:"distance_meters" json:"distance_meters"`
	ElevationGainMeters float64       `bson:"elevation_gain_meters" json:"elevation_gain_meters"`
	Calories            float64       `bson:"calories" json:"calories"`
	RoutePoints         []RoutePoint  `bson:"route_points" json:"route_points"`
	StartedAt           time.Time     `bson:"started_at" json:"started_at"`
	CreatedAt           time.Time     `bson:"created_at" json:"created_at"`
}

type CreateWorkoutRequest struct {
	ActivityType        string       `json:"activity_type"`
	Title               string       `json:"title"`
	DurationSeconds     float64      `json:"duration_seconds"`
	DistanceMeters      float64      `json:"distance_meters"`
	ElevationGainMeters float64      `json:"elevation_gain_meters"`
	Calories            float64      `json:"calories"`
	RoutePoints         []RoutePoint `json:"route_points"`
	StartedAt           time.Time    `json:"started_at"`
}
