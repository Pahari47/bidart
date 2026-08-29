package models

import (
	"crypto/rand"
	"fmt"
	"time"
)

func GenerateTimeID() string {
	// Get year and month format
	timePrefix := time.Now().Format("200601") // YYYYMM
	
	const chars = "abcdefghijklmnopqrstuvwxyz123456789"
	bytes := make([]byte, 4)
	rand.Read(bytes)
	
	for i, b := range bytes {
		bytes[i] = chars[b%byte(len(chars))]
	}
	
	return fmt.Sprintf("%s-%s", timePrefix, string(bytes))
}

type Art struct {
	Id string `bson:"_id" json:"id"`
	UserId string `bson:"userId" json:"userId"`
	Title string `bson:"title" json:"title"`
	Description string `bson:"description" json:"description"`
	ImageUrl string `bson:"imageUrl" json:"imageUrl"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}