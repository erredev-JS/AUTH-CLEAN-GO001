package	db

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

func Connect(){
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb+srv://rodricomilonas_db_user:admin@cluster0.bsai3d3.mongodb.net/?appName=Cluster0"))
	if err != nil {
		log.Fatal(err)
	}
	
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Error al conectar a MongoDB: ", err)
	}

	Client = client
	log.Println("Conectado a MongoDB")
}