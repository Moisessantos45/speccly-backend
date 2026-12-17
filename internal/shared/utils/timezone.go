package utils

import (
	"os"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

const defaultAppTimezone = "America/Mexico_City"

var (
	appLocOnce sync.Once
	appLoc     *time.Location
)

// AppLocation retorna la zona horaria configurada en APP_TIMEZONE (default America/Mexico_City).
func AppLocation() *time.Location {
	appLocOnce.Do(func() {
		tz := strings.TrimSpace(os.Getenv("APP_TIMEZONE"))
		if tz == "" {
			tz = defaultAppTimezone
		}
		loc, err := time.LoadLocation(tz)
		if err != nil {
			loc = time.FixedZone("CST", -6*60*60)
		}
		appLoc = loc
	})
	return appLoc
}

// AppTodayUTC retorna la fecha calendario de hoy en la zona horaria de la aplicación,
// normalizada a 00:00:00 UTC para comparar directamente contra time.Parse("2006-01-02", ...).
func AppTodayUTC() time.Time {
	now := time.Now().In(AppLocation())
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// AppTodayString retorna la fecha de hoy en formato YYYY-MM-DD en la zona horaria de la aplicación.
func AppTodayString() string {
	return time.Now().In(AppLocation()).Format("2006-01-02")
}
