package main

import (
	"context"
	"log"
	"net"

	"github.com/VeeRomanoff/database/internal/pb"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedDBServer
}

func (s *server) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskResponse, error) {
	log.Printf("Получен запрос на создание задачи с ID: %v", req) // Добавь логику обработки
	return &pb.CreateTaskResponse{}, nil                          // Замени на реальную логику
}

func main() {
	lis, err := net.Listen("tcp", ":2003")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srvr := grpc.NewServer()
	pb.RegisterDBServer(srvr, &server{})
	log.Printf("server datbase is listening at %v", lis.Addr())

	if err = srvr.Serve(lis); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
