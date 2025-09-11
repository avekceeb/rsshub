package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"rsshub/database"
	"rsshub/models"
	"slices"
	"strconv"
	"time"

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

	router.GET("/rss/:id", getPage)
	router.POST("/ch", createChannel)
	router.GET("/ch/new", newChannel)
	router.GET("/ch", getChannelsAll)
	router.GET("/ch/:id", getChannel)
	router.GET("/ch/:id/items", getItems)
	router.GET("/bydate", byDate)
	router.GET("/rss/bydate", getItemsByDate)

	router.Run(":8080") // nolint: errcheck
}

func newChannel(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty url"})
		return
	}
	client := &http.Client{
		Transport: &http.Transport{
			Proxy: nil,
		},
		Timeout: 10 * time.Second, // Set a timeout for the client
	}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close() // nolint: errcheck
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return
	}
	var ch models.RssChannel
	var ch0 models.RssChannel
	ch.LoadFromXml(body)
	// fmt.Println(ch)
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
	fmt.Printf("Response Status: %s\n", resp.Status)
	fmt.Printf("Response Body (partial): %s...\n", body[:50]) // Print a partial body
}

func getPage(c *gin.Context) {
	var chs []models.RssChannel
	var items []models.RssItem
	var limit int = 5
	var offset int = 0
	chid := c.Param("id")
	if chid == "" {
		chid = "1"
	}
	id, _ := strconv.Atoi(chid)
	count := c.Query("count")
	if count != "" {
		limit, _ = strconv.Atoi(count)
	}
	start := c.Query("start")
	if start != "" {
		offset, _ = strconv.Atoi(start)
	}
	if err := database.DB.Find(&chs).Error; err != nil {
		fmt.Printf("Che Error: <%s>\n", err)
	}
	if len(chs) > 0 {
		if err := database.DB.
			Order("pub_date desc").
			Limit(limit).Offset(offset).
			Find(&items, "ch_id = ?", chid).
			Error; err != nil {
			fmt.Printf("It Error: <%s>\n", err)
		}
	}
	// sugar for search in loop:
	idx := slices.IndexFunc(chs,
		func(c models.RssChannel) bool {
			return c.Id == uint(id)
		})
	chs[idx].Selected = true
	c.HTML(http.StatusOK, "index.html", gin.H{
		"chs":   chs,
		"items": items,
		"title": chs[idx].Title,
		"chid":  chid,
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
	// ShouldBindXML does not fit beacause of error with no UTF encodings
	// so reading POST data manually
	request := c.Request
	body, _ := io.ReadAll(request.Body)
	defer request.Body.Close()
	ch.LoadFromXml(body)
	// fmt.Println(ch)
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

func byDate(c *gin.Context) {
	var items []models.RssItem
	f, _ := url.QueryUnescape("03%20Sep%202025%2001%3A00%3A00%20-0300")
	u, _ := url.QueryUnescape("05%20Sep%202025%2001%3A00%3A00%20-0300")
	from := models.RfcFromString(f)
	until := models.RfcFromString(u)
	database.DB.Where("pub_date > ? and pub_date < ?", from, until).Find(&items)
	c.JSON(http.StatusOK, items)
}

func getItemsByDate(c *gin.Context) {
	d := c.Query("date")
	if d == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty date"})
		return
	}
	var items []models.RssItem
	ds, _ := url.QueryUnescape(d)
	from, until := models.RfcFromString(ds).PlusMinusDays(1)
	// TODO: limit
	database.DB.Where("pub_date > ? and pub_date < ?", from, until).Find(&items)
	// c.JSON(http.StatusOK, items)
	var chs []models.RssChannel // TODO: cache channels
	if err := database.DB.Find(&chs).Error; err != nil {
		fmt.Printf("Che Error: <%s>\n", err)
	}
	c.HTML(http.StatusOK, "index.html", gin.H{
		"chs":   chs,
		"items": items,
		"title": fmt.Sprintf("News around %s", ds),
		"chid":  "",
	})
}
