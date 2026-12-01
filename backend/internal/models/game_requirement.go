package models

import "time"

type GameRequirement struct {
    ID                uint      `gorm:"primaryKey" json:"id"`
    GameID            uint      `gorm:"not null;uniqueIndex:idx_game_requirement_unique,priority:1" json:"game_id"`
    Platform          string    `gorm:"size:50;not null;default:windows;uniqueIndex:idx_game_requirement_unique,priority:2" json:"platform"`
    RequirementType   string    `gorm:"size:20;not null;uniqueIndex:idx_game_requirement_unique,priority:3" json:"requirement_type"`
    OperatingSystem   string    `gorm:"size:255" json:"operating_system"`
    Processor         string    `gorm:"size:255" json:"processor"`
    Memory            string    `gorm:"size:100" json:"memory"`
    Graphics          string    `gorm:"size:255" json:"graphics"`
    DirectX           string    `gorm:"size:100" json:"direct_x"`
    Storage           string    `gorm:"size:100" json:"storage"`
    AdditionalNotes   string    `gorm:"type:text" json:"additional_notes"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}
