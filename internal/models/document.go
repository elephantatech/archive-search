package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentStatus string

const (
	StatusPending    DocumentStatus = "pending"
	StatusProcessing DocumentStatus = "processing"
	StatusReady      DocumentStatus = "ready"
	StatusError      DocumentStatus = "error"
)

type Document struct {
	ID           uuid.UUID      `gorm:"type:text;primaryKey" json:"id"`
	UserID       uuid.UUID      `gorm:"type:text;index;not null" json:"user_id"`
	Filename     string         `gorm:"not null" json:"filename"`
	FileType     string         `gorm:"not null" json:"file_type"`
	FilePath     string         `gorm:"not null" json:"-"`
	FileSize     int64          `json:"file_size"`
	Title        string         `json:"title"`
	PageCount    int            `json:"page_count"`
	ChunkCount   int            `json:"chunk_count"`
	Status       DocumentStatus `gorm:"default:pending" json:"status"`
	ErrorMessage *string        `json:"error_message,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

func (d *Document) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

type Page struct {
	ID         uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	DocumentID uuid.UUID `gorm:"type:text;index;not null" json:"document_id"`
	PageNumber int       `gorm:"not null" json:"page_number"`
	CharCount  int       `json:"char_count"`
}

func (p *Page) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}
