package main

import (
	"net/http"
	"rsshub/database"
	"rsshub/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDatabase()
	database.DB.AutoMigrate(&models.Product{})    // nolint: errcheck
	database.DB.AutoMigrate(&models.RssItem{})    // nolint: errcheck
	database.DB.AutoMigrate(&models.RssChannel{}) // nolint: errcheck

	database.DB.Create(&models.RssItem{
		Title: "Blah",
		Link:  "Link",
		Descr: "Description",
		// Guid string `xml:guid`
		PubDate: models.RfcTime{},
	})

	// database.DB.Create(&models.Product{Name: "XXXX", Price: 99.99})
	// database.DB.Create(&models.Product{Name: "Abcdef", Price: 100.1})

	router := gin.Default()

	router.LoadHTMLGlob("www/templates/*")

	// router.StaticFS("/more_static", http.Dir("my_file_system"))
	router.StaticFile("/favicon.ico", "./www/favicon.ico")

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":   "Gin Template Example",
			"message": "Welcome to the Gin template demonstration!",
		})
	})

	// Routes
	router.POST("/products", createProduct)
	router.GET("/products", getProducts)
	router.GET("/products/:id", getProductByID)
	router.PUT("/products/:id", updateProduct)
	router.DELETE("/products/:id", deleteProduct)

	router.Run(":8080") // nolint: errcheck
}

func createProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&product)
	c.JSON(http.StatusOK, product)
}

func getProducts(c *gin.Context) {
	var products []models.Product
	database.DB.Find(&products)
	c.JSON(http.StatusOK, products)
}

func getProductByID(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}
	c.JSON(http.StatusOK, product)
}

func updateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&product)
	c.JSON(http.StatusOK, product)
}

func deleteProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	database.DB.Delete(&product)
	c.JSON(http.StatusOK, gin.H{"message": "Product deleted"})
}
