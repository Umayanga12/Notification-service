🚀 Notification System using gRPC and RabbitMQ
📘 Overview

This project is a microservice-based notification system built using Go, Protocol Buffers (Protobuf), and gRPC.
It allows trading signal publishers to send buy/sell notifications to specific users or subscriber groups asynchronously via RabbitMQ message queues.

It’s designed as a reusable, plug-and-play service that can be integrated into any backend system requiring asynchronous user notifications.

⚙️ Key Features

🔹 gRPC API for publishing trading signals

🐇 RabbitMQ integration for reliable, asynchronous message delivery

👤 Targeted user notifications (send to specific users or groups)

💾 Persistent delivery (queue ensures messages aren’t lost)

🧩 Microservice-ready architecture (can integrate with any existing system)

🐳 Dockerized environment for quick setup and scalability

🧰 Tech Stack
Component	Technology
Language	Go (Golang)
Communication	gRPC + Protocol Buffers
Message Broker	RabbitMQ
Containerization	Docker + Docker Compose
Database (optional)	PostgreSQL or MongoDB (for logging notifications)

🧪 How It Works

Publisher (trading system or admin) calls the gRPC endpoint:

rpc SendNotification(NotificationRequest) returns (NotificationResponse);


The gRPC service publishes the message to a RabbitMQ queue.

A background worker service consumes the queue messages and:

Filters based on the user or topic.

Sends or logs the notification.

💡 Example gRPC Message
message NotificationRequest {
  string user_id = 1;
  string title = 2;
  string payload = 3;
  string category = 4;
  int64 timestamp = 5;
}

🐳 Docker Setup
# Clone the repo
git clone https://github.com/<your-username>/trading-signal-notifier.git
cd trading-signal-notifier

# Run with Docker Compose
docker-compose up --build


This spins up:

notification-service (gRPC publisher)

notification-worker (RabbitMQ consumer)

rabbitmq broker container

Access RabbitMQ management console at http://localhost:15672

Default user/pass: guest / guest

🧩 Integration Example

You can easily plug this service into any backend:

POST /publish-signal
{
  "user_id": "user123",
  "title": "Buy BTC",
  "payload": "Target 42000"
}


The service handles queueing and guaranteed delivery automatically.

📈 Future Enhancements

🔸 Add WebSocket gateway for live push notifications

🔸 Add user subscriptions per category (crypto, forex, stocks)

🔸 Add database logging and delivery analytics

🔸 Replace RabbitMQ with Kafka for high-volume streaming
