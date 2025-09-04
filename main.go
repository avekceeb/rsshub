package main

import (
	"fmt"
	"net/http"
	"rsshub/database"
	"rsshub/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDatabase()
	database.DB.AutoMigrate(&models.RssItem{})    // nolint: errcheck
	database.DB.AutoMigrate(&models.RssChannel{}) // nolint: errcheck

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

	router.POST("/channel", createChannel)
	router.GET("/channel/:id", getChannel)
	// Routes
	// router.PUT("/products/:id", updateProduct)
	// router.DELETE("/products/:id", deleteProduct)
	// id := c.Param("id")

	router.Run(":8080") // nolint: errcheck
}

func getChannel(c *gin.Context) {
	id := c.Param("id")
	var ch models.RssChannel
	if err := database.DB.First(&ch, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Channel not found"})
		return
	}
	fmt.Printf("Items:<%d>\n", len(ch.Items))
	c.JSON(http.StatusOK, ch)
}

func createChannel(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty url"})
		return
	}
	var ch models.RssChannel
	if err := c.ShouldBindXML(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Println(ch)
	var ch0 models.RssChannel
	if err := database.DB.First(&ch0, "url = ?", url).Error; err != nil {
		fmt.Printf("Not found: <%s>\n", url)
		fmt.Printf("Title: <%s>\n", ch.Title)
		ch.Validate()
		ch.Url = url
		database.DB.Create(&ch)
		c.JSON(http.StatusOK, ch)
	} else {
		fmt.Printf("Skipping...Found: <%s>\n", url)
	}

}

// func getProducts(c *gin.Context) {
// 	var products []models.Product
// 	database.DB.Find(&products)
// 	c.JSON(http.StatusOK, products)
// }

// func getProductByID(c *gin.Context) {
// 	var product models.Product
// 	if err := database.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, product)
// }

// func updateProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := database.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
// 		return
// 	}

// 	if err := c.ShouldBindJSON(&product); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	database.DB.Save(&product)
// 	c.JSON(http.StatusOK, product)
// }

// func deleteProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := database.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
// 		return
// 	}

// 	database.DB.Delete(&product)
// 	c.JSON(http.StatusOK, gin.H{"message": "Product deleted"})
// }
