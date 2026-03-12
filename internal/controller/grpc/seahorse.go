package grpc

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"persianblack.com/seahorse/config"
	"persianblack.com/seahorse/internal/models"
	"persianblack.com/seahorse/internal/usecase"
	pb "persianblack.com/seahorse/pkg/grpcserver"
)

// server is used to implement seahorse.SeahorseServer.
type server struct {
	pb.UnimplementedSeahorseServer
	usecase usecase.Seahorse
	config  config.Config
}

func newSeahorseRoutes(s *grpc.Server, u usecase.Seahorse, config config.Config) {
	pb.RegisterSeahorseServer(s, &server{usecase: u, config: config})
}

func (s *server) isClientIdValid(md metadata.MD) bool {
	clientId := md.Get("x-client-id")
	if len(clientId) > 0 {
		apiKey := md.Get("x-client-id")[0]
		return s.config.Auth.ClientId == apiKey
	}
	return false
}

// RegisterConsumer is used to register a consumer on the seahorse server
func (s *server) RegisterConsumer(ctx context.Context, request *pb.RegisterConsumerRequest) (*pb.Empty, error) {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "RegisterConsumer", "application": "Infra", "consumer_group": request.ConsumerGroup}
	start := time.Now()
	log.WithFields(fields).Info("gRPC register consumer request received...")

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		if !s.isClientIdValid(md) {
			return &pb.Empty{}, status.Errorf(codes.Unauthenticated, "Invalid client id")
		}
	} else {
		return &pb.Empty{}, status.Errorf(codes.InvalidArgument, "Invalid header. Header metadata not found")
	}
	consumerTopics := make([]models.ConsumerTopic, len(request.Topics))
	for index, topic := range request.Topics {
		consumerTopics[index] = models.ConsumerTopic{
			Name: topic.Name,
			TTL:  topic.Ttl,
		}
	}
	err := s.usecase.RegisterConsumer(ctx, &models.RegisterConsumerRequest{
		ConsumerGroup: request.ConsumerGroup,
		Server:        request.Server,
		Topics:        consumerTopics,
	})
	responseTime := time.Since(start)
	log.WithFields(fields).Info(fmt.Sprintf("completed gRPC register consumer request in %v..", responseTime))
	return &pb.Empty{}, err
}

// ShutdownConsumer is used to shutdown a consumer on the seahorse server so we don't keep send it messages
func (s *server) ShutdownConsumer(ctx context.Context, request *pb.ShutdownRequest) (*pb.Empty, error) {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "ShutdownConsumer", "application": "Infra", "consumer_group": request.ConsumerGroup}
	start := time.Now()
	log.WithFields(fields).Info("gRPC shutdown consumer request received...")

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		if !s.isClientIdValid(md) {
			return &pb.Empty{}, status.Errorf(codes.Unauthenticated, "Invalid client id")
		}
	} else {
		return &pb.Empty{}, status.Errorf(codes.InvalidArgument, "Invalid header. Header metadata not found")
	}

	err := s.usecase.ShutdownConsumer(ctx, request.ConsumerGroup)
	responseTime := time.Since(start)
	log.WithFields(fields).Info(fmt.Sprintf("completed gRPC shutdown consumer request in %v..", responseTime))
	return &pb.Empty{}, err
}

// PublishEvent is used to publish an event to the seahorse server
func (s *server) PublishEvent(ctx context.Context, request *pb.PublishRequest) (*pb.Empty, error) {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "PublishEvent", "application": "Infra", "consumer_topic": request.Topic}
	start := time.Now()
	log.WithFields(fields).Info("gRPC publish request received...")

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		if !s.isClientIdValid(md) {
			return &pb.Empty{}, status.Errorf(codes.Unauthenticated, "Invalid client id")
		}
	} else {
		return &pb.Empty{}, status.Errorf(codes.InvalidArgument, "Invalid header. Header metadata not found")
	}

	err := s.usecase.HandlePublisher(ctx, &models.PublishRequest{
		Topic:   request.Topic,
		Message: request.Message,
	})
	responseTime := time.Since(start)
	log.WithFields(fields).Info(fmt.Sprintf("completed gRPC publish event request in %v..", responseTime))
	return &pb.Empty{}, err
}

// MarkEventAsProcessed marks an event as processed so seahorse doesn't retry sending that message again
func (s *server) MarkEventAsProcessed(ctx context.Context, request *pb.QueueRequest) (*pb.Empty, error) {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "PublishEvent", "application": "Infra", "queue_id": request.QueueId}
	start := time.Now()
	log.WithFields(fields).Info("gRPC mark event as processed request received...")

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		if !s.isClientIdValid(md) {
			return &pb.Empty{}, status.Errorf(codes.Unauthenticated, "Invalid client id")
		}
	} else {
		return &pb.Empty{}, status.Errorf(codes.InvalidArgument, "Invalid header. Header metadata not found")
	}
	queueId, err := uuid.Parse(request.QueueId)
	if err != nil {
		return &pb.Empty{}, err
	}
	err = s.usecase.AcknowledgeMessageAsProcessed(ctx, queueId)
	responseTime := time.Since(start)
	log.WithFields(fields).Info(fmt.Sprintf("completed gRPC mark event as processed request in %v..", responseTime))
	return &pb.Empty{}, err
}
