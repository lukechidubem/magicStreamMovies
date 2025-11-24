package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Event struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	EventID string `bson:"event_id" json:"event_id"`
	OwnerID string `bson:"owner_id" json:"owner_id"`
	Name string `bson:"name" json:"name" validate:"required,min=3"`
	Description string `bson:"description" json:"description" validate:"required,min=10"`
	EventDate time.Time `bson:"event_date" json:"event_date" validate:"required"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}