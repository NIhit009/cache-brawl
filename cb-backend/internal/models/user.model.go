package models

type User struct {
	ID string `bson:"_id,omitempty"`
	Username string `bson:"username"`
	Rating int `bson:"rating"`
	Email string `bson:"email"`
	Password string `bson:"password"`
}