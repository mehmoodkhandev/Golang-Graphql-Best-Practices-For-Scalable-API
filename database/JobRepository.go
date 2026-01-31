package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/mehmoodkhandev/gql-mongodb/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type JobRepository interface {
	GetJob(id string) (*model.JobListing, error)
	GetJobs() ([]*model.JobListing, error)
	CreateJobListing(input model.CreateJobListingInput) (*model.CreateJobResponse, error)
	UpdateJobListing(id string, input model.UpdateJobListingInput) (*model.UpdateJobResponse, error)
	DeleteJobListing(id string) (*model.DeleteJobResponse, error)
}

type MongoJobRepository struct {
	collection *mongo.Collection
}

// Constructor to create a JobRepository
func NewJobRepository(db *DB) JobRepository {
	return &MongoJobRepository{
		collection: db.Database.Collection("jobs"),
	}
}

// CRUD methods

func (r *MongoJobRepository) GetJob(id string) (*model.JobListing, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	filter := bson.M{"_id": objID}
	if err != nil {
		return nil, fmt.Errorf("invalid ID: %v", err)
	}
	var job model.JobListing
	err = r.collection.FindOne(ctx, filter).Decode(&job)
	if err != nil {
		return nil, err
	}

	return &job, nil
}

func (r *MongoJobRepository) GetJobs() ([]*model.JobListing, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var jobs []*model.JobListing
	filter := bson.D{}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		log.Fatal(err)
	}
	if err = cursor.All(context.TODO(), &jobs); err != nil {
		panic(err)
	}

	return jobs, nil
}

func (r *MongoJobRepository) CreateJobListing(input model.CreateJobListingInput) (*model.CreateJobResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	inserted, err := r.collection.InsertOne(ctx, bson.M{
		"title":       input.Title,
		"description": input.Description,
		"url":         input.URL,
		"company":     input.Company,
	})
	if err != nil {
		log.Fatal(err)
	}
	insertedID := inserted.InsertedID.(primitive.ObjectID).Hex()

	jobResp := &model.JobListingResponse{
		ID:          insertedID,
		Title:       &input.Title,
		Description: &input.Description,
		Company:     &input.Company,
		URL:         &input.URL,
	}

	job := model.CreateJobResponse{
		JobID:   insertedID,
		Job:     jobResp,
		Success: true,
	}
	return &job, nil
}

func (r *MongoJobRepository) UpdateJobListing(
	id string,
	input model.UpdateJobListingInput,
) (*model.UpdateJobResponse, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	updatedJobInfo := bson.M{}

	if input.Title != nil {
		updatedJobInfo["title"] = *input.Title
	}
	if input.Description != nil {
		updatedJobInfo["description"] = *input.Description
	}
	if input.URL != nil {
		updatedJobInfo["url"] = *input.URL
	}
	if input.Company != nil {
		updatedJobInfo["company"] = *input.Company
	}

	if len(updatedJobInfo) == 0 {
		return nil, errors.New("no fields provided for update")
	}

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updatedJobInfo}

	var updatedJob model.JobListingResponse

	err = r.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updatedJob)

	if err != nil {
		return nil, err
	}

	response := &model.UpdateJobResponse{
		JobID:   id,
		Job:     &updatedJob,
		Success: true,
	}

	return response, nil
}

func (r *MongoJobRepository) DeleteJobListing(id string) (*model.DeleteJobResponse, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objId, _ := primitive.ObjectIDFromHex(id)
	filter := bson.M{"_id": objId}
	_, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		log.Fatal(err)
	}

	return &model.DeleteJobResponse{DeleteJobID: id, Success: true}, nil
}
