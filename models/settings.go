package models

type UserChannel struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type AppSettings struct {
	DbPath          string        `json:"dbPath"       gorm:"-"`
	ItemsPerPage    int           `json:"itemsPerPage"`
	WebTimeout      int           `json:"webTimeout"`
	DefaultChannels []UserChannel `json:"channels"     gorm:"-"`
}
