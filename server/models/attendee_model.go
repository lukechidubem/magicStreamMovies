package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Attendee struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	UserID string `bson:"userer_id" json:"userer_id"`
	EventID string `bson:"event_id" json:"event_id"`
}