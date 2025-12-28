package main

import (
	"backend/handlers"
	"backend/models"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	godotenv.Load()
	db, err := gorm.Open(sqlite.Open("ielts.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("DB Connection Error")
	}

	db.AutoMigrate(&models.StudySet{}, &models.Flashcard{})
	r := gin.Default()

	// CORS chuẩn để không bị chặn khi gọi từ localhost:3000
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	h := &handlers.FlashcardHandler{DB: db}

	api := r.Group("/api")
	{
		// CRUD Học phần (Sets)
		api.GET("/sets", func(c *gin.Context) {
			var sets []models.StudySet
			db.Find(&sets)
			c.JSON(200, sets)
		})
		api.POST("/sets", func(c *gin.Context) {
			var set models.StudySet
			c.ShouldBindJSON(&set)
			db.Create(&set)
			c.JSON(200, set)
		})
		api.PUT("/sets/:id", func(c *gin.Context) {
			var set models.StudySet
			if err := db.First(&set, c.Param("id")).Error; err == nil {
				c.ShouldBindJSON(&set)
				db.Save(&set)
				c.JSON(200, set)
			}
		})
		api.DELETE("/sets/:id", func(c *gin.Context) {
			db.Delete(&models.StudySet{}, c.Param("id"))
			c.JSON(200, gin.H{"status": "deleted"})
		})

		// CRUD Thẻ (Cards)
		api.GET("/sets/:id/cards", func(c *gin.Context) {
			var cards []models.Flashcard
			db.Where("set_id = ?", c.Param("id")).Find(&cards)
			c.JSON(200, cards)
		})
		api.POST("/cards", h.CreateFlashcard)
		api.DELETE("/cards/:id", func(c *gin.Context) {
			db.Delete(&models.Flashcard{}, c.Param("id"))
			c.JSON(200, gin.H{"status": "deleted"})
		})
	}
	r.Run(":8080")
}
