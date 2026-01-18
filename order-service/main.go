package main

import (
	"log"
	"net"

	pb "goeats/proto/order"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, &OrderServer{})

	log.Println("Order Service running on :50051")
	grpcServer.Serve(lis)
}
