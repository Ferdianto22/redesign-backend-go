package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Models
type Article struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Event struct {
	ID          int    `json:"id"`
	Day         string `json:"day"`
	Date        string `json:"date"`
	Description string `json:"description"`
}

type Program struct {
	ID          int    `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var (
	articles []Article
	events   []Event
	programs []Program
	nextID   = 1
)

// Initialize data
func initData() {
	articles = []Article{
		{
			ID:        1,
			Title:     "Kunjungan Mahasiswa Malaysia",
			Content:   "Universitas Sriwijaya menyambut kedatangan delapan mahasiswa dari Faculty of Electrical Technology and Engineering, Universiti Teknikal Malaysia Melaka (UTeM).",
			CreatedAt: time.Now(),
		},
		{
			ID:        2,
			Title:     "Workshop Teknologi Terbaru",
			Content:   "Kegiatan workshop teknologi terbaru yang diadakan oleh Fakultas Ilmu Komputer sukses menarik banyak peserta.",
			CreatedAt: time.Now().AddDate(0, 0, -1),
		},
		{
			ID:        3,
			Title:     "Sharing Session Alumni",
			Content:   "Alumni Fakultas Ilmu Komputer berbagi pengalaman di industri IT kepada mahasiswa baru.",
			CreatedAt: time.Now().AddDate(0, 0, -2),
		},
	}

	events = []Event{
		{ID: 1, Day: "Tue", Date: "05", Description: "Kunjungan Fakultas Ilmu Komputer Universitas Sriwijaya ke IPB University"},
		{ID: 2, Day: "Thu", Date: "17", Description: "Fakultas Ilmu Komputer Universitas Sriwijaya kembali melepas alumni baru / Yudisium Ke-75"},
		{ID: 3, Day: "Mon", Date: "31", Description: "Selamat Hari Raya Idul Fitri 1446 H"},
	}

	programs = []Program{
		{ID: 1, Code: "SK", Name: "Sistem Komputer", Description: "Program Studi Sistem Komputer"},
		{ID: 2, Code: "IF", Name: "Informatika", Description: "Program Studi Informatika"},
		{ID: 3, Code: "SI", Name: "Sistem Informasi", Description: "Program Studi Sistem Informasi"},
	}

	nextID = 4
	println("✅ Sample data loaded successfully!")
}

// API Handlers
func getArticles(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   articles,
	})
}

func getArticle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for _, article := range articles {
		if article.ID == id {
			c.JSON(http.StatusOK, gin.H{
				"status": "success",
				"data":   article,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
}

func createArticle(c *gin.Context) {
	var newArticle Article
	if err := c.ShouldBindJSON(&newArticle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newArticle.ID = nextID
	newArticle.CreatedAt = time.Now()
	nextID++

	articles = append(articles, newArticle)

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   newArticle,
	})
}

func getEvents(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   events,
	})
}

func getPrograms(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   programs,
	})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"message": "Sriwijaya University API is running!",
		"time":    time.Now(),
	})
}

func main() {
	initData()

	r := gin.Default()

	// CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173", "http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	r.Use(cors.New(config))

	// Routes
	api := r.Group("/api")
	{
		api.GET("/health", healthCheck)
		api.GET("/articles", getArticles)
		api.GET("/articles/:id", getArticle)
		api.POST("/articles", createArticle)
		api.GET("/events", getEvents)
		api.GET("/programs", getPrograms)
	}

	println("🚀 Starting Sriwijaya University API...")
	println("📍 Server running at: http://localhost:8080")
	println("🔗 Test endpoints:")
	println("   http://localhost:8080/api/health")
	println("   http://localhost:8080/api/articles")
	println("   http://localhost:8080/api/events")
	println("   http://localhost:8080/api/programs")

	r.Run(":8080")
}