package main

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var errDuplicate = errors.New("duplicate user")

// userStore is the persistence the account logic needs. Find* return (nil, nil) when nothing matches.
type userStore interface {
	FindByID(ctx context.Context, id string) (*UserProfile, error)
	FindByGoogleSub(ctx context.Context, sub string) (*UserProfile, error)
	FindByEmail(ctx context.Context, email string) (*UserProfile, error)
	Insert(ctx context.Context, u *UserProfile) error // errDuplicate on a unique violation
	Update(ctx context.Context, u *UserProfile) error // full replace by id
}

type mongoUserStore struct {
	coll *mongo.Collection
}

func newMongoUserStore(client *mongo.Client) *mongoUserStore {
	return &mongoUserStore{coll: client.Database("NFL-Pickems").Collection("UserProfile")}
}

// ensureIndexes makes email unique among profiles that have one. Failure (for example
// pre-existing duplicate emails) is reported but not fatal.
func (s *mongoUserStore) ensureIndexes(ctx context.Context) error {
	_, err := s.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}},
		Options: options.Index().
			SetName("email_unique").
			SetUnique(true).
			SetPartialFilterExpression(bson.D{{Key: "email", Value: bson.D{{Key: "$gt", Value: ""}}}}),
	})
	return err
}

func (s *mongoUserStore) findOne(ctx context.Context, filter bson.D) (*UserProfile, error) {
	var u UserProfile
	err := s.coll.FindOne(ctx, filter).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *mongoUserStore) FindByID(ctx context.Context, id string) (*UserProfile, error) {
	return s.findOne(ctx, bson.D{{Key: "_id", Value: id}})
}

// Profiles created before account linking use the Google subject as their _id and have no googleSub field.
func (s *mongoUserStore) FindByGoogleSub(ctx context.Context, sub string) (*UserProfile, error) {
	return s.findOne(ctx, bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "googleSub", Value: sub}},
		bson.D{{Key: "_id", Value: sub}},
	}}})
}

func (s *mongoUserStore) FindByEmail(ctx context.Context, email string) (*UserProfile, error) {
	return s.findOne(ctx, bson.D{{Key: "email", Value: email}})
}

func (s *mongoUserStore) Insert(ctx context.Context, u *UserProfile) error {
	_, err := s.coll.InsertOne(ctx, u)
	if mongo.IsDuplicateKeyError(err) {
		return errDuplicate
	}
	return err
}

func (s *mongoUserStore) Update(ctx context.Context, u *UserProfile) error {
	_, err := s.coll.ReplaceOne(ctx, bson.D{{Key: "_id", Value: u.Id}}, u)
	return err
}
