package services

import (
	"context"
	"fmt"
	"newly/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ImageService struct {
	collection *mongo.Collection
}

func NewImageService() *ImageService {
	// Initialize with your MongoDB connection
	// This is a placeholder - integrate with your existing DB connection
	return &ImageService{}
}

func (s *ImageService) SetCollection(collection *mongo.Collection) {
	s.collection = collection
}

func (s *ImageService) SaveImage(image *models.Image) error {
	if s.collection == nil {
		// If no DB configured, just return nil (file-only storage)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Upsert: update if exists, insert if not
	filter := bson.M{"id": image.ID, "type": image.Type}
	update := bson.M{
		"$set": image,
	}
	opts := options.Update().SetUpsert(true)

	_, err := s.collection.UpdateOne(ctx, filter, update, opts)
	return err
}

func (s *ImageService) GetImage(id string, imageType models.ImageType) (*models.Image, error) {
	if s.collection == nil {
		return nil, fmt.Errorf("database not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var image models.Image
	err := s.collection.FindOne(ctx, bson.M{
		"id":   id,
		"type": imageType,
	}).Decode(&image)

	if err != nil {
		return nil, err
	}

	return &image, nil
}

func (s *ImageService) GetImagesByType(imageType models.ImageType) ([]*models.Image, error) {
	if s.collection == nil {
		return []*models.Image{}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.M{"type": imageType})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var images []*models.Image
	if err := cursor.All(ctx, &images); err != nil {
		return nil, err
	}

	return images, nil
}

func (s *ImageService) GetAllImages() ([]*models.Image, error) {
	if s.collection == nil {
		return []*models.Image{}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var images []*models.Image
	if err := cursor.All(ctx, &images); err != nil {
		return nil, err
	}

	return images, nil
}

func (s *ImageService) DeleteImage(id string, imageType models.ImageType) error {
	if s.collection == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.collection.DeleteOne(ctx, bson.M{
		"id":   id,
		"type": imageType,
	})
	return err
}
