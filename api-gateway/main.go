package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	orderpb "goeats/proto/order"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CreateOrderRequest struct {
	UserID       string `json:"user_id"`
	RestaurantID string `json:"restaurant_id"`
}

func main() {
	log.Println("Connecting to Order Service...")
	clientConn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer clientConn.Close()

	orderClient := orderpb.NewOrderServiceClient(clientConn)

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req CreateOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		resp, err := orderClient.CreateOrder(
			context.Background(),
			&orderpb.CreateOrderRequest{
				UserId:       req.UserID,
				RestaurantId: req.RestaurantID,
			},
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	log.Println("API Gateway running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
