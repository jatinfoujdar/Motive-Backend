package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Workout struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	AppleSub        string        `bson:"apple_sub,omitempty" json:"apple_sub,omitempty"`
	GoogleSub       string        `bson:"google_sub,omitempty" json:"google_sub,omitempty"`
	Email           string        `bson:"email,omitempty" json:"email,omitempty"`
	Name            string        `bson:"name" json:"name"`
	Username        string        `bson:"username,omitempty" json:"username,omitempty"`
	Bio             string        `bson:"bio" json:"bio"`
	DistanceUnit    string        `bson:"distance_unit" json:"distance_unit"`
	ProfilePhotoURL string        `bson:"profile_photo_url,omitempty" json:"profile_photo_url,omitempty"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time     `bson:"updated_at" json:"updated_at"`
}
