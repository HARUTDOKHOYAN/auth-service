// Package repository provides data-access helpers over MongoDB.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/aircase/auth-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ErrNotFound is returned when no user matches the query.
var ErrNotFound = errors.New("user not found")

// ErrDuplicateEmail is returned when an email is already registered.
var ErrDuplicateEmail = errors.New("email already in use")

// UserRepository persists and retrieves users.
type UserRepository struct {
	coll *mongo.Collection
}

// NewUserRepository builds a repository over the users collection and ensures
// the unique index on email exists.
func NewUserRepository(ctx context.Context, db *mongo.Database) (*UserRepository, error) {
	coll := db.Collection("users")

	_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, fmt.Errorf("repository: ensure email index: %w", err)
	}

	return &UserRepository{coll: coll}, nil
}

// Create inserts a new user, assigning the generated ID back onto it.
// It returns ErrDuplicateEmail when the email is already taken.
func (r *UserRepository) Create(ctx context.Context, u *model.User) error {
	res, err := r.coll.InsertOne(ctx, u)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrDuplicateEmail
		}
		return fmt.Errorf("repository: create user: %w", err)
	}

	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		u.ID = id
	}
	return nil
}

// FindByEmail returns the user with the given email, or ErrNotFound.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := r.coll.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&u)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: find user by email: %w", err)
	}
	return &u, nil
}
