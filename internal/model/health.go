package model

import "time"

type ServiceStatus struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Name      string    `json:"name" gorm:"type:varchar(100);not null"`
    URL       string    `json:"url" gorm:"type:varchar(255);not null"`
    Status    bool      `json:"status" gorm:"default:false"`
    LastCheck time.Time `json:"last_check"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}