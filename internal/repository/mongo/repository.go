package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"presignedservice/internal/model"
)

type UploadedFileRepository struct {
	coll *mongo.Collection
}

func NewUploadedFileRepository(ctx context.Context, db *mongo.Database) (*UploadedFileRepository, error) {
	r := &UploadedFileRepository{coll: db.Collection("uploaded_files")}
	if err := r.ensureIndexes(ctx); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *UploadedFileRepository) ensureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "object_key", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
	})
	if err != nil {
		return fmt.Errorf("create indexes: %w", err)
	}
	return nil
}

func (r *UploadedFileRepository) UpsertByObjectKey(ctx context.Context, file model.UploadedFile) error {
	if file.UpdatedAt.IsZero() {
		file.UpdatedAt = time.Now().UTC()
	}
	update := bson.M{
		"$set": bson.M{
			"user_id":           file.UserID,
			"bucket":            file.Bucket,
			"object_key":        file.ObjectKey,
			"original_filename": file.OriginalFilename,
			"content_type":      file.ContentType,
			"size":              file.Size,
			"status":            file.Status,
			"updated_at":        file.UpdatedAt,
		},
		"$setOnInsert": bson.M{
			"created_at": file.CreatedAt,
		},
	}

	_, err := r.coll.UpdateOne(
		ctx,
		bson.M{"object_key": file.ObjectKey},
		update,
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return fmt.Errorf("upsert uploaded file: %w", err)
	}
	return nil
}

func (r *UploadedFileRepository) FindByObjectKey(ctx context.Context, objectKey string) (*model.UploadedFile, error) {
	var file model.UploadedFile
	if err := r.coll.FindOne(ctx, bson.M{"object_key": objectKey}).Decode(&file); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("find uploaded file: %w", err)
	}
	return &file, nil
}
