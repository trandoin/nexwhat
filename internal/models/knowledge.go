package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// Float64Array stores a vector embedding as JSONB in PostgreSQL (works without pgvector).
type Float64Array []float64

func (f Float64Array) Value() (driver.Value, error) {
	if f == nil {
		return "[]", nil
	}
	b, err := json.Marshal(f)
	return string(b), err
}

func (f *Float64Array) Scan(value any) error {
	if value == nil {
		*f = nil
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into Float64Array", value)
	}
	return json.Unmarshal(bytes, f)
}

// KnowledgeDocument represents a business-uploaded PDF, text file, URL, or Q&A doc for RAG.
type KnowledgeDocument struct {
	BaseModel
	OrganizationID uuid.UUID  `gorm:"type:uuid;index;not null" json:"organization_id"`
	Title          string     `gorm:"size:255;not null" json:"title"`
	SourceType     string     `gorm:"size:30;not null;default:'pdf'" json:"source_type"` // pdf, txt, md, csv, url, text
	FileName       string     `gorm:"size:255" json:"file_name,omitempty"`
	SourceURL      string     `gorm:"type:text" json:"source_url,omitempty"`
	FileSize       int64      `gorm:"default:0" json:"file_size"`
	Status         string     `gorm:"size:30;default:'indexed'" json:"status"` // processing, indexed, failed
	ErrorMessage   string     `gorm:"type:text" json:"error_message,omitempty"`
	ChunkCount     int        `gorm:"default:0" json:"chunk_count"`
	RawPreview     string     `gorm:"type:text" json:"raw_preview,omitempty"`
	CreatedByID    *uuid.UUID `gorm:"type:uuid" json:"created_by_id,omitempty"`
}

func (KnowledgeDocument) TableName() string {
	return "knowledge_documents"
}

// KnowledgeChunk stores an indexed text chunk and its Vertex AI vector embedding per organization.
type KnowledgeChunk struct {
	BaseModel
	OrganizationID uuid.UUID    `gorm:"type:uuid;index;not null" json:"organization_id"`
	DocumentID     uuid.UUID    `gorm:"type:uuid;index;not null" json:"document_id"`
	DocumentTitle  string       `gorm:"size:255" json:"document_title"`
	ChunkIndex     int          `gorm:"default:0" json:"chunk_index"`
	Content        string       `gorm:"type:text;not null" json:"content"`
	Embedding      Float64Array `gorm:"type:jsonb;default:'[]'" json:"-"`
	TokenCount     int          `gorm:"default:0" json:"token_count"`
}

func (KnowledgeChunk) TableName() string {
	return "knowledge_chunks"
}
