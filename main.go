package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"rsshub/database"
	"rsshub/models"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var httpClient *http.Client
var allChannels []models.RssChannel
var appSettings models.AppSettings

func reloadChannels() error {
	return database.DB.Find(&allChannels).Error
}

func copyChannels(selected_idx int) []models.RssChannel {
	var chs []models.RssChannel = make([]models.RssChannel, len(allChannels))
	copy(chs, allChannels)
	if selected_idx < 0 {
		return chs
	}
	idx := slices.IndexFunc(chs,
		func(c models.RssChannel) bool {
			return c.Id == uint(selected_idx)
		})
	if idx >= 0 && len(chs) > idx {
		chs[idx].Selected = true
	}
	return chs
}

func getItemsByChannel(items *[]models.RssItem, channelId int, limit int, offset int) error {
	return database.DB.
		Order("pub_date desc").
		Limit(limit).Offset(offset).
		Find(items, "ch_id = ?", channelId).
		Error
}

func doesItemExist(item *models.RssItem) bool {
	var existing models.RssItem // TODO: is there a way to check just count
	if err := database.DB.First(
		&existing,
		"ch_id = ? and title = ?",
		item.ChId,
		item.Title).Error; err != nil {
		return false
	}
	return true
}

func doesChannelExist(ch *models.RssChannel) bool {
	var existing models.RssChannel
	if err := database.DB.First(
		&existing,
		"url = ?",
		ch.Url).Error; err != nil {
		return false
	}
	return true
}

func LoadAppSettings(configPath string, config *models.AppSettings) {
	if _, err := os.Stat(configPath); err == nil {
		var data []byte
		data, _ = os.ReadFile(configPath)
		_ = json.Unmarshal(data, config)
	} else {
		fmt.Printf("File <> not found, skipping\n")
	}
}

func main() {
	configPath := flag.String("config", "", "Initial config file")
	flag.Parse()
	appSettings = models.AppSettings{DbPath: "test.db", ItemsPerPage: 25, DefaultChannels: []models.UserChannel{}}
	if *configPath != "" {
		LoadAppSettings(*configPath, &appSettings)
	}
	fmt.Printf("\n%v\n", appSettings)
	database.ConnectDatabase(appSettings.DbPath)
	database.DB.AutoMigrate(&models.RssItem{})    // nolint: errcheck
	database.DB.AutoMigrate(&models.RssChannel{}) // nolint: errcheck

	if err := reloadChannels(); err != nil {
		fmt.Printf("Error loading channels: %s", err)
	}

	httpClient = &http.Client{
		Transport: &http.Transport{
			Proxy: nil,
		},
		Timeout: time.Duration(appSettings.WebTimeout) * time.Second, // Set a timeout for the client
	}

	router := gin.Default()

	router.LoadHTMLGlob("www/templates/*")
	router.StaticFS("/static", http.Dir("www/static"))
	router.StaticFile("/favicon.ico", "./www/favicon.ico")

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/rss/1")
	})
	router.GET("/rss/:id", getPage)
	router.GET("/rss/down/:id", downChannel)
	router.POST("/ch", createChannel)
	router.GET("/ch/new", newChannel)
	router.GET("/rss/bydate", getItemsByDate)

	router.GET("/reset", resetToDefault)

	router.Run(":8080") // nolint: errcheck
}

func newChannel(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty url"})
		return
	}
	resp, err := httpClient.Get(url)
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
	if err := ch.LoadFromXml(body); err != nil {
		fmt.Printf("Error Decoding Xml: %v\n", err)
		c.JSON(http.StatusBadRequest, err)
	}
	if err := database.DB.First(&ch0, "url = ?", url).Error; err != nil {
		fmt.Printf("Not found: <%s>\n", url)
		fmt.Printf("Title: <%s>\n", ch.Title)
		ch.Validate()
		ch.Url = url
		database.DB.Create(&ch)
		reloadChannels()
		c.JSON(http.StatusOK, ch)
	} else {
		fmt.Printf("Skipping...Found: <%s>\n", url)
	}
	fmt.Printf("Response Status: %s\n", resp.Status)
	fmt.Printf("Response Body (partial): %s...\n", body[:50]) // Print a partial body
}

func downChannel(c *gin.Context) {
	chid := c.Param("id")
	if chid == "" {
		chid = "1"
	}
	selected_ch_id, _ := strconv.Atoi(chid)
	var ch models.RssChannel
	if err := database.DB.First(&ch, chid).Error; err != nil {
		fmt.Printf("Ch not found: <%s>\n", chid)
		return
	}
	resp, err := httpClient.Get(ch.Url)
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
	if err := ch.LoadFromXml(body); err != nil {
		fmt.Printf("Error Decoding Xml: %v\n", err)
		c.JSON(http.StatusBadRequest, err)
	}
	ch.Validate()
	for _, item := range ch.Items {
		// TODO: update ch.Date
		// TODO: find most recent item and set its time to channel
		item.ChId = uint(selected_ch_id)
		// check duplicate/old items and push to DB check by title+date
		if !doesItemExist(&item) {
			database.DB.Save(&item)
		}
	}
	c.HTML(http.StatusOK, "index.html", gin.H{
		"chs":   copyChannels(selected_ch_id),
		"items": ch.Items,
		"title": ch.Title,
		"chid":  chid,
	})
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
		if err := getItemsByChannel(&items, id, limit, offset); err != nil {
			fmt.Printf("It Error: <%s>\n", err)
		}
	}
	// TODO: if there is no items at all?
	// TODO: common code
	title := "...."
	idx := slices.IndexFunc(chs,
		func(c models.RssChannel) bool {
			return c.Id == uint(id)
		})
	if idx >= 1 {
		chs[idx].Selected = true
		title = chs[idx].Title
	}
	c.HTML(http.StatusOK, "index.html", gin.H{
		"chs":   chs,
		"items": items,
		"title": title,
		"chid":  chid,
	})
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
	c.HTML(http.StatusOK, "index.html", gin.H{
		"chs":   copyChannels(-1),
		"items": items,
		"title": fmt.Sprintf("News around %s", ds),
		"chid":  "",
	})
}

func resetToDefault(c *gin.Context) {
	database.DB.Where("keep == ?", false).Delete(&models.RssItem{})
	for _, uch := range appSettings.DefaultChannels {
		ch := models.RssChannel{Url: uch.Url, Title: uch.Name}
		if !doesChannelExist(&ch) {
			database.DB.Save(&ch)
		}
	}
	c.Redirect(http.StatusMovedPermanently, "/rss/1")
}
