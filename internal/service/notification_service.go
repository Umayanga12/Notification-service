package service

import (
	"context"
	"log"
	"notification-service/internal/rabbitmq"
	"notification-service/notificationpb"
)

type NotificationService struct {
	notificationpb.UnimplementedNotificationServiceServer
}

func (s *NotificationService) SendNotification(ctx context.Context, req *notificationpb.NotificationRequest) (*notificationpb.NotificationResponse, error) {
	log.Printf("Received notification: ID=%s, Title=%s, Payload=%s, Metadata=%v, Timestamp=%d", req)

	message := "[" + req.GetTitle() + "] " + req.Payload
	err := rabbitmq.Publish(message)
	if err != nil {
		return &notificationpb.NotificationResponse{
			Success: false,
			Message: err.Error(),
		}, err
	}

	return &notificationpb.NotificationResponse{
		Success: true,
		Message: "Notification sent successfully",
	}, nil
}
