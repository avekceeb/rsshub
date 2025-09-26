package models

type UserChannel struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type AppSettings struct {
	DbSqlitePath        string        `json:"dbSqlitePath"       gorm:"-"`
	DbHost              string        `json:"dbHost"             gorm:"-"`
	DbUser              string        `json:"dbUser"             gorm:"-"`
	DbPassword          string        `json:"dbPassword"         gorm:"-"`
	DbName              string        `json:"dbName"             gorm:"-"`
	DbPort              string        `json:"dbPort"             gorm:"-"`
	ItemsPerPage        int           `json:"itemsPerPage"`
	WebTimeoutSeconds   int           `json:"webTimeoutSeconds"`
	KeepItemsDays       int           `json:"keepItemsDays"`
	CheckUpdatesMinutes int           `json:"checkUpdatesMinutes"`
	DefaultChannels     []UserChannel `json:"channels"           gorm:"-"`
}
