package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/lukechidubem/magicStreamMovies/server/controllers"
	"github.com/lukechidubem/magicStreamMovies/server/middleware"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupProtectedRoutes(router *gin.Engine, client *mongo.Client){
	router.Use(middleware.AuthMiddleware())

	router.GET("/movies/:imdb_id", controller.GetMovie(client))
	router.POST("/addmovie", controller.AddMovie(client))
	router.GET("/recommendedmovies", controller.GetRecommendedMovies(client))
	router.PATCH("/updatereview/:imdb_id", controller.AdminReviewUpdate(client))

	router.POST("/addevent", controller.CreateEvent(client))
	router.GET("/event/:event_id", controller.GetEvent(client))
	router.PATCH("/updateevent/:event_id", controller.UpdateEvent(client))
	router.DELETE("/event/:event_id", controller.DeleteEvent(client))


}