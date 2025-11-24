package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lukechidubem/magicStreamMovies/server/database"
	"github.com/lukechidubem/magicStreamMovies/server/models"
	"github.com/lukechidubem/magicStreamMovies/server/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)


func CreateEvent(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		
		ctx, cancel := context.WithTimeout(c, 100*time.Second)
		defer cancel()

		var event models.Event

		if err := c.ShouldBindJSON(&event); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return 
		}

		if err := validate.Struct(event); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
			return 
		}
		
		userId, err := utils.GetUserIdFromContext(c)
		
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User Id not found in context"})
			return 
		}
		
		var eventCollection *mongo.Collection = database.OpenCollection("events", client)

		event.EventID = bson.NewObjectID().Hex()
		event.CreatedAt = time.Now()
		event.UpdatedAt = time.Now()
		event.OwnerID = userId

		result, err := eventCollection.InsertOne(ctx, event)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event."})
			return 
		}

		c.JSON(http.StatusCreated, result)

	}
}

func GetEvent(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c, 100*time.Second)
		defer cancel()

		eventID := c.Param("event_id")

		if eventID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event ID is required."})
			return 
		}

		var event models.Event

		var eventCollection *mongo.Collection = database.OpenCollection("events", client)


		err := eventCollection.FindOne(ctx, bson.M{"event_id": eventID}).Decode(&event)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "event Not found."})
			return 
		}

		c.JSON(http.StatusOK, event)

	}
}

func UpdateEvent(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		var resp struct {
			result models.Event
		}

		userId, err := utils.GetUserIdFromContext(c)

		ctx, cancel := context.WithTimeout(c, 100*time.Second)
		defer cancel()
		
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User Id not found in context"})
			return 
		}

		eventId := c.Param("event_id")

		if eventId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Event id required"})
			return 
		}


		var foundEvent models.Event

		var eventCollection *mongo.Collection = database.OpenCollection("events", client)


		err = eventCollection.FindOne(ctx, bson.M{"event_id": eventId}).Decode(&foundEvent)


		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return 
		}

		if userId != foundEvent.OwnerID {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Only event owner can update event"})
			return 
		}

		var event models.Event
		

		if err := c.ShouldBindJSON(&event); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return 
		}

		filter := bson.D{{Key:"event_id", Value: eventId}}
		// filter := bson.M{"imdb_id":  movieId}

		update := bson.M{
			"$set": bson.M{
				"name": event.Name,
				"description": event.Description,
				"event_date": event.EventDate,
				"event_id": foundEvent.EventID,
				"created_at": foundEvent.CreatedAt,
				"updated_at": time.Now(),
				"owner_id": foundEvent.OwnerID,
				"_id": foundEvent.ID,
			},
		}

		result, err := eventCollection.UpdateOne(ctx, filter, update)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error":  err.Error()})
			return 
		}

		if result.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found."})
			return 
		}

		resp.result.Name = event.Name
		resp.result.Description = event.Description
		resp.result.EventDate = event.EventDate
		resp.result.EventID = foundEvent.EventID
		resp.result.OwnerID =foundEvent.OwnerID
		resp.result.ID =foundEvent.ID

		c.JSON(http.StatusOK, resp.result)

	}
}

func GetEvents(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c, 100*time.Second)
		defer cancel()

		var events []models.Event

		var eventCollection *mongo.Collection = database.OpenCollection("events", client)


		cursor, err := eventCollection.Find(ctx, bson.M{})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events."})
			return 
		}
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &events); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode events."})
			return 

		}

		c.JSON(http.StatusOK, events)

	}
}

func DeleteEvent(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, err := utils.GetUserRoleFromContext(c)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Role not found in context"})
			return 
		}

		if role != "ADMIN" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User must be an Admin"})
			return 
		}

		ctx, cancel := context.WithTimeout(c, 100*time.Second)
		defer cancel()

		eventID := c.Param("event_id")

		if eventID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event ID is required."})
			return 
		}

		var event models.Event

		var eventCollection *mongo.Collection = database.OpenCollection("events", client)


		// err := eventCollection.FindOne(ctx, bson.M{"event_id": eventID}).Decode(&event)

		 err = eventCollection.FindOneAndDelete(ctx, bson.M{"event_id": eventID}).Decode(&event)


		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "event to delete Not found."})
			return 
		}

		c.JSON(http.StatusOK, "event deleted")

	}
}
