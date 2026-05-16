package models

import (
	"time"

	"gorm.io/gorm"
)

type ProcessConfig struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:255;not null" json:"name" binding:"required,min=1"`
	Command   string         `gorm:"size:255;not null" json:"command" binding:"required,min=1"`
	Args      string         `gorm:"size:255" json:"args"`
	Directory string         `gorm:"size:255" json:"directory"`
	StartCron string         `gorm:"size:100" json:"start_cron"`
	StopCron  string         `gorm:"size:100" json:"stop_cron"`
	AutoStart bool           `gorm:"default:false" json:"auto_start"`
	Status    string         `gorm:"size:50;default:'stopped'" json:"status"` // running, stopped, error
	LastRun   *time.Time     `json:"last_run"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
