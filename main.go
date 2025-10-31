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

func reloadChannels() {
	err := database.DB.Find(&allChannels).Error
	if err != nil {
		fmt.Printf("Error reloading: %s\n", err)
	}
}

func copyChannels(selected_idx int) []models.RssChannel {
	var chs = make([]models.RssChannel, len(allChannels))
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

func backgroundJob() {
	for {
		for _, ch := range allChannels {
			fmt.Printf("%s [%s] download\n", time.Now().UTC(), ch.Title)
			doChannelDownload(&ch)
			time.Sleep(5 * time.Second)
		}
		time.Sleep(time.Duration(appSettings.CheckUpdatesMinutes) * time.Minute)
	}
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

// TODO: from web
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
		reloadChannels() // TODO: check error
		c.JSON(http.StatusOK, ch)
	}
}

func doChannelDownload(ch *models.RssChannel) {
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
		return
	}
	ch.Validate()
	// database.DB.Model(&models.RssChannel{}).
	// 	Where("id = ?", ch.Id).Update("build", ch.Build)
	database.DB.Model(&ch).Updates(models.RssChannel{Build: ch.Build, LastUpdateOK: true})
	for _, item := range ch.Items {
		item.ChId = ch.Id
		// check duplicate/old items and push to DB check by title+date
		if !doesItemExist(&item) {
			database.DB.Save(&item)
		} else {
			fmt.Printf("Item already exists: %s!\n", item.Title)
		}
	}
}

func deleteChannel(c *gin.Context) {
	chid := c.Param("id")
	if chid == "" {
		fmt.Println("Error deleting channel: no ch id!")
	}
	var ch models.RssChannel
	if err := database.DB.First(&ch, chid).Error; err != nil {
		fmt.Printf("Ch not found: <%s>\n", chid)
		return
	}
	if err := database.DB.Where("ch_id = ?", chid).Delete(&models.RssItem{}).Error; err != nil {
		fmt.Printf("Error deleting items: %s\n", err)
		return
	}
	database.DB.Delete(&ch)
	c.Redirect(http.StatusMovedPermanently, "/")
}

func downChannel(c *gin.Context) {
	chid := c.Param("id")
	if chid == "" { // TODO: error
		chid = "1"
	}
	selected_ch_id, _ := strconv.Atoi(chid)
	var ch models.RssChannel
	if err := database.DB.First(&ch, chid).Error; err != nil {
		fmt.Printf("Ch not found: <%s>\n", chid)
		return
	}
	doChannelDownload(&ch)
	c.Redirect(http.StatusMovedPermanently, fmt.Sprintf("/rss/%d", selected_ch_id))
}

func updateChannel(c *gin.Context) {
	chid := c.PostForm("channel-id")
	if chid == "" {
		chid = "0"
	}
	id, _ := strconv.Atoi(chid) // TODO: errcheck
	// TODO: validate if empty etc
	title := c.PostForm("channel-title")
	url := c.PostForm("channel-url")
	lang := c.PostForm("channel-lang")
	descr := c.PostForm("channel-descr")
	ch := models.RssChannel{Id: uint(id)}
	if id == 0 {
		ch.Title = title
		ch.Descr = descr
		ch.Lang = lang
		ch.Validate()
		ch.Url = url
		database.DB.Create(&ch)
		id = int(ch.Id)
	} else {
		database.DB.Model(&ch).Updates(
			models.RssChannel{Title: title, Url: url, Descr: descr, Lang: lang})
	}
	reloadChannels() // TODO: check error
	c.Redirect(http.StatusMovedPermanently, fmt.Sprintf("/rss/%d", id))
}

func editChannel(c *gin.Context) {
	chid := c.Query("chid")
	var ch models.RssChannel
	pageTitle := "New channel"
	if chid != "" {
		if err := database.DB.First(&ch, chid).Error; err != nil {
			fmt.Printf("Ch not found: <%s>\n", chid)
		} else {
			pageTitle = "Edit channel"
		}
	}
	fmt.Printf("<<<%s>>>", ch.Build.ToString())
	c.HTML(http.StatusOK, "edit-channel.html", gin.H{
		"pageTitle": pageTitle,
		"ch":        ch,
	})
}

func getChannel(c *gin.Context) {
	var chs []models.RssChannel
	var items []models.RssItem
	var offset = 0
	chid := c.Param("id")
	if chid == "" {
		chid = "1"
	}
	id, _ := strconv.Atoi(chid)
	start := c.Query("start")
	if start != "" {
		offset, _ = strconv.Atoi(start)
	}
	if err := database.DB.Find(&chs).Error; err != nil {
		fmt.Printf("Che Error: <%s>\n", err)
	}
	if len(chs) > 0 {
		if err := getItemsByChannel(&items, id, appSettings.ItemsPerPage, offset); err != nil {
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
	if idx >= 0 {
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

func main() {
	configPath := flag.String("config", "", "Initial config file")
	flag.Parse()
	appSettings = models.AppSettings{
		DbSqlitePath:        "",
		ItemsPerPage:        25,
		CheckUpdatesMinutes: 60,
		DefaultChannels:     []models.UserChannel{}}
	if *configPath != "" {
		LoadAppSettings(*configPath, &appSettings)
	}
	fmt.Printf("\n%v\n", appSettings)
	database.ConnectDatabase(&appSettings)
	database.DB.AutoMigrate(&models.RssChannel{}) // nolint: errcheck
	database.DB.AutoMigrate(&models.RssItem{})    // nolint: errcheck

	reloadChannels()

	httpClient = &http.Client{
		Transport: &http.Transport{
			Proxy: nil,
		},
		Timeout: time.Duration(appSettings.WebTimeoutSeconds) * time.Second, // Set a timeout for the client
	}

	router := gin.Default()

	router.LoadHTMLGlob("www/templates/*")
	router.StaticFS("/static", http.Dir("www/static"))
	router.StaticFile("/favicon.ico", "./www/favicon.ico")

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/rss/1")
	})
	router.GET("/rss/:id", getChannel)
	router.GET("/rss/down/:id", downChannel)
	router.GET("/rss/delete/:id", deleteChannel)

	// edit channel
	router.GET("/rss/edit", editChannel)
	router.POST("/rss/update", updateChannel)

	router.GET("/ch/new", newChannel)
	router.GET("/rss/bydate", getItemsByDate)

	router.GET("/reset", resetToDefault)

	router.GET("/item/:id/set-keep", func(c *gin.Context) {
		it_id := c.Param("id")
		if err := database.DB.
			Model(&models.RssItem{}).
			Where("id = ?", it_id).
			Update("keep", true).Error; err != nil {
			c.String(http.StatusBadRequest, fmt.Sprintf("Item [%s] update error: %s", it_id, err))
		} else {
			c.String(http.StatusOK, fmt.Sprintf("Item [%s] updated", it_id))
		}
	})

	router.GET("/item/:id/unset-keep", func(c *gin.Context) {
		it_id := c.Param("id")
		if err := database.DB.
			Model(&models.RssItem{}).
			Where("id = ?", it_id).
			Update("keep", false).Error; err != nil {
			c.String(http.StatusBadRequest, fmt.Sprintf("Item [%s] update error: %s", it_id, err))
		} else {
			c.String(http.StatusOK, fmt.Sprintf("Item [%s] updated", it_id))
		}
	})

	go backgroundJob()

	router.Run(":9090") // nolint: errcheck
}
