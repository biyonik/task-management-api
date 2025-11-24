// -----------------------------------------------------------------------------
// Attachment Model
// -----------------------------------------------------------------------------
// Kart dosya eklerini temsil eder. Kartlara dosya yüklenebilir.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Attachment, bir dosya ekini temsil eder
type Attachment struct {
	BaseModel
	CardID      int64      `json:"card_id" db:"card_id"`
	UserID      int64      `json:"user_id" db:"user_id"` // Yükleyen kullanıcı
	FileName    string     `json:"file_name" db:"file_name"`
	FileSize    int64      `json:"file_size" db:"file_size"` // Bytes cinsinden
	MimeType    string     `json:"mime_type" db:"mime_type"`
	StoragePath string     `json:"-" db:"storage_path"` // Internal storage path
	FileURL     string     `json:"file_url" db:"file_url"`
	DeletedAt   *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	Card *Card `json:"card,omitempty" db:"-"`
	User *User `json:"user,omitempty" db:"-"`
}

// IsImage, dosyanın resim olup olmadığını kontrol eder
func (a *Attachment) IsImage() bool {
	imageTypes := []string{"image/jpeg", "image/png", "image/gif", "image/webp", "image/svg+xml"}
	for _, imgType := range imageTypes {
		if a.MimeType == imgType {
			return true
		}
	}
	return false
}

// FileSizeKB, dosya boyutunu KB cinsinden döndürür
func (a *Attachment) FileSizeKB() float64 {
	return float64(a.FileSize) / 1024.0
}

// FileSizeMB, dosya boyutunu MB cinsinden döndürür
func (a *Attachment) FileSizeMB() float64 {
	return float64(a.FileSize) / (1024.0 * 1024.0)
}
