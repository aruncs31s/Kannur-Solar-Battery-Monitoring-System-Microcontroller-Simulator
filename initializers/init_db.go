package initializers

import (
	"github.com/aruncs31s/Kannur-Solar-Battery-Monitoring-System-Microcontroller-Simulator/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	DB.AutoMigrate(&model.BatteryVoltage{})
}
