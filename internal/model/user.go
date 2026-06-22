// Package model holds the persisted domain documents.
package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// User is a registered account stored in the users collection.
type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string        `bson:"email"         json:"email"`
	PasswordHash string        `bson:"password_hash" json:"-"` // never serialized out
	CreatedAt    time.Time     `bson:"created_at"    json:"created_at"`
}
