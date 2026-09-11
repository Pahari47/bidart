package models

import "time"

type Bid struct {
	Id string `bson:"_id" json:"id"`
	ArtId string `bson:"artId" json:"artId"`
	UserId string `bson:"userId" json:"userId"`
	Amount int `bson:"amount" json:"amount"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}