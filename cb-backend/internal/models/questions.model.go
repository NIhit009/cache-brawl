package models

type Question struct {
	ID string `bson:"_id"`
	Title string `bson:"title"`
	Description string `bson:"description"`
	Category string `bson:"category"`
	Scenerio string `bson:"scenerio"`
}
