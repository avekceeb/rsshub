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

	router := gin.Default()

	router.LoadHTMLGlob("www/templates/*")
	router.StaticFS("/static", http.Dir("www/static"))
	router.StaticFile("/favicon.ico", "./www/favicon.ico")

	router.GET("/", func(c *gin.Context) {
		var chs []models.RssChannel
		var items []models.RssItem
		if err := database.DB.Find(&chs).Error; err != nil {
			fmt.Printf("Error: <%s>\n", err)
		}
		if len(chs) > 0 {
			if err := database.DB.Find(&items, "ch_id = ?", chs[0].Id).Error; err == nil {
				fmt.Printf("Error: <%s>\n", err)
			}
		}
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":   "Gin Template Example",
			"message": "Welcome to the Gin template demonstration!",
			"chs":     chs,
			"items":   items,
		})
	})

	router.GET("/rss/:id", getPage)
	router.POST("/ch", createChannel)
	router.GET("/ch", getChannelsAll)
	router.GET("/ch/:id", getChannel)
	router.GET("/ch/:id/items", getItems)

	router.Run(":8080") // nolint: errcheck
}

func getPage(c *gin.Context) {
	var chs []models.RssChannel
	var items []models.RssItem
	chid := c.Param("id")
	if chid == "" {
		chid = "1"
	}
	if err := database.DB.Find(&chs).Error; err != nil {
		fmt.Printf("Che Error: <%s>\n", err)
	}
	if len(chs) > 0 {
		if err := database.DB.Find(&items, "ch_id = ?", chid).Error; err == nil {
			fmt.Printf("It Error: <%s>\n", err)
		}
	}
	c.HTML(http.StatusOK, "index.html", gin.H{
		"chs":   chs,
		"items": items,
	})
}

func getChannelsAll(c *gin.Context) {
	var chs []models.RssChannel
	if err := database.DB.Find(&chs).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Channels not found"})
		return
	}
	c.JSON(http.StatusOK, chs)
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

func getItems(c *gin.Context) {
	chid := c.Param("id")
	var items []models.RssItem
	if err := database.DB.Find(&items, "ch_id = ?", chid).Error; err == nil {
		fmt.Printf("Not found: <%s>\n", chid)
		c.JSON(http.StatusOK, items)
	} else {
		fmt.Printf("Not Found: <%s>\n", chid)
	}
}
