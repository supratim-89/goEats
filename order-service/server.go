package main

import (
	"context"
	"fmt"
	"time"

	pb "goeats/proto/order"
)

type OrderServer struct {
	pb.UnimplementedOrderServiceServer
}

func (s *OrderServer) CreateOrder(
	ctx context.Context,
	req *pb.CreateOrderRequest,
) (*pb.OrderResponse, error) {

	orderID := fmt.Sprintf("order-%d", time.Now().Unix())

	return &pb.OrderResponse{
		OrderId: orderID,
		Status:  "CREATED",
	}, nil
}
