package main

import (
	"context"
	"log"
	"net"

	pb "go-fastapi-microservices/proto"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedProductServiceServer
}

func (s *server) GetProducts(ctx context.Context, req *pb.ProductEmpty) (*pb.ProductList, error) {
	products := []*pb.Product{
		{Id: 1, Name: "Laptop", Price: 999.99},
		{Id: 2, Name: "Phone", Price: 599.99},
	}
	return &pb.ProductList{Products: products}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterProductServiceServer(s, &server{})

	log.Println("Product gRPC service running on :50053")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
