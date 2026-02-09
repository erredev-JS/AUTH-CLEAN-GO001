package repository

import (
	"context"
	"time"

	"go-api/internal/domain/enterprise"
	"go-api/internal/infra/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type EnterpriseRepository struct {
	Collection *mongo.Collection
}

func NewEnterpriseRepository() *EnterpriseRepository {
	return &EnterpriseRepository{
		Collection: db.Client.Database("testdb").Collection("enterprises"),
	}
}

func (r *EnterpriseRepository) Create(e *enterprise.Enterprise) error {
	ctx, cancels := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancels()
	result, err := r.Collection.InsertOne(ctx, e)
	e.ID = result.InsertedID.(primitive.ObjectID).Hex()
	if err != nil {
		return err
	}
	return nil
}

func (r *EnterpriseRepository) GetAll() ([]enterprise.Enterprise, error){
	ctx, cancels := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancels()
	cursor, err := r.Collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var enterprises []enterprise.Enterprise
	if err := cursor.All(ctx, &enterprises); err != nil {
		return nil, err
	}
	return enterprises, nil
}

func (r *EnterpriseRepository) FindByEmail(email string) (*enterprise.Enterprise, error){
	ctx, cancels := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancels()
	var e enterprise.Enterprise
	// Find one enterprise by email native http querie
	err := r.Collection.FindOne(ctx, bson.M{"email": email}).Decode(&e)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

