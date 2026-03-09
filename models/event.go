package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Event struct {
	ID           primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Title        string               `bson:"title" json:"title"`
	Description  string               `bson:"description" json:"description"`
	Location     string               `bson:"location" json:"location"`
	Date         time.Time            `bson:"date" json:"date"`
	Capacity     int                  `bson:"capacity" json:"capacity"`
	CreatorID    primitive.ObjectID   `bson:"creator_id" json:"creator_id"`
	Participants []primitive.ObjectID `bson:"participants" json:"participants"`
	CreatedAt    time.Time            `bson:"created_at" json:"created_at"`
}
