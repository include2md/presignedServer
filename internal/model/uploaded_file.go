package model

import "time"

type UploadStatus string

const (
	UploadStatusPending  UploadStatus = "pending"
	UploadStatusUploaded UploadStatus = "uploaded"
	UploadStatusFailed   UploadStatus = "failed"
)

type UploadedFile struct {
	ID               string       `bson:"_id,omitempty" json:"id,omitempty"`
	UserID           string       `bson:"user_id" json:"userId"`
	Bucket           string       `bson:"bucket" json:"bucket"`
	ObjectKey        string       `bson:"object_key" json:"objectKey"`
	OriginalFilename string       `bson:"original_filename" json:"originalFilename"`
	ContentType      string       `bson:"content_type" json:"contentType"`
	Size             int64        `bson:"size" json:"size"`
	Status           UploadStatus `bson:"status" json:"status"`
	CreatedAt        time.Time    `bson:"created_at" json:"createdAt"`
	UpdatedAt        time.Time    `bson:"updated_at" json:"updatedAt"`
}
