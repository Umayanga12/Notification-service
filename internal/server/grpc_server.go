package server

import (
	"log"
	"net"
	"notification-service/internal/service"
	"notification-service/notificationpb"

	"google.golang.org/grpc"
)

func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	s := grpc.NewServer()
	notificationpb.RegisterNotificationServiceServer(s, &service.NotificationService{})
	log.Println("gRPC server is running on port 50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
