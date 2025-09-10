package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	pb "go-fastapi-microservices/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Inventory struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

type GraphQLResponse struct {
	Data interface{} `json:"data"`
}

func main() {
	// Connect to gRPC product service
	productConn, _ := grpc.Dial("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	productClient := pb.NewProductServiceClient(productConn)

	http.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		query := r.URL.Query().Get("query")
		
		switch query {
		case "products":
			resp, _ := productClient.GetProducts(context.Background(), &pb.ProductEmpty{})
			json.NewEncoder(w).Encode(GraphQLResponse{Data: map[string]interface{}{"products": resp.Products}})
		case "inventory":
			// Call FastAPI service
			inventory := []Inventory{{ProductID: 1, Quantity: 50}, {ProductID: 2, Quantity: 30}}
			json.NewEncoder(w).Encode(GraphQLResponse{Data: map[string]interface{}{"inventory": inventory}})
		}
	})

	log.Println("GraphQL server for Go+FastAPI microservices running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
