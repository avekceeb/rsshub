package models

type UserChannel struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type AppSettings struct {
	DbPath              string        `json:"dbPath"            gorm:"-"`
	ItemsPerPage        int           `json:"itemsPerPage"`
	WebTimeoutSeconds   int           `json:"webTimeoutSeconds"`
	KeepItemsDays       int           `json:"keepItemsDays"`
	CheckUpdatesMinutes int           `json:"checkUpdatesMinutes"`
	DefaultChannels     []UserChannel `json:"channels"           gorm:"-"`
}
