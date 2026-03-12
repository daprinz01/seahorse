package integration_test

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"testing"
	"time"

	. "github.com/Eun/go-hit"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	pb "persianblack.com/seahorse/pkg/grpcserver"
)

const (
	// Attempts connection
	host       = "app:8083"
	healthPath = "http://" + host + "/healthz"
	attempts   = 20

	// HTTP REST
	basePath = "http://" + host + "/v1"
	clientId = "persianblacktest"

	//gRPC
	gRPCServer = "app:8093"
)

func TestMain(m *testing.M) {
	err := healthCheck(attempts)
	if err != nil {
		log.Fatalf("Integration tests: host %s is not available: %s", host, err)
	}

	log.Printf("Integration tests: host %s is available", host)

	code := m.Run()
	os.Exit(code)
}

func healthCheck(attempts int) error {
	var err error

	for attempts > 0 {
		err = Do(Get(healthPath), Expect().Status().Equal(http.StatusOK))
		if err == nil {
			return nil
		}

		log.Printf("Integration tests: url %s is not available, attempts left: %d", healthPath, attempts)

		time.Sleep(time.Second)

		attempts--
	}

	return err
}

// GRPC : Register Consumer/Consumer Group
func TestGRPCRegisterConsumer(t *testing.T) {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.Dial(gRPCServer, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewSeahorseClient(conn)

	authorization := metadata.New(map[string]string{"x-client-id": clientId})
	// contentType := metadata.New(map[string]string{"ContentType": "bytes"})
	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)

	ctx = metadata.NewOutgoingContext(ctx, authorization)
	// ctx = metadata.AppendToOutgoingContext(ctx, "content-type", "bytes")
	defer cancel()

	var header metadata.MD
	_, err = c.RegisterConsumer(ctx, &pb.RegisterConsumerRequest{
		ConsumerGroup: "test-consumer-group",
		Server:        "host.docker.internal:8293",
		Topics: []*pb.ConsumerTopic{
			{
				Name: "user-created",
				Ttl:  3600,
			},
			{
				Name: "user-updated",
				Ttl:  360000,
			},
			{
				Name: "user-deleted",
				Ttl:  36000000,
			},
		},
	},
		grpc.Header(&header))
	if err != nil {
		t.Fatalf("could not register consumer group: %v", err)
	}
	t.Logf("successfully send registered test consumer group")
}

// GRPC : Publish Event
func TestGRPCPublishEvent(t *testing.T) {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.Dial(gRPCServer, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewSeahorseClient(conn)

	authorization := metadata.New(map[string]string{"x-client-id": clientId})
	// contentType := metadata.New(map[string]string{"ContentType": "bytes"})
	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)

	ctx = metadata.NewOutgoingContext(ctx, authorization)
	// ctx = metadata.AppendToOutgoingContext(ctx, "content-type", "bytes")
	defer cancel()

	var header metadata.MD
	_, err = c.PublishEvent(ctx, &pb.PublishRequest{
		Topic:   "user-created",
		Message: "{\"id\": \"1\", \"username\": \"seahorse\", \"full_name\": \"Seahorse Inc.\"}",
	},
		grpc.Header(&header))
	if err != nil {
		t.Fatalf("could not publish event: %v", err)
	}
	t.Logf("successfully published event")
}

// GRPC : Publish Event
func TestGRPCMarkEventAsProcessed(t *testing.T) {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.Dial(gRPCServer, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewSeahorseClient(conn)

	authorization := metadata.New(map[string]string{"x-client-id": clientId})
	// contentType := metadata.New(map[string]string{"ContentType": "bytes"})
	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)

	ctx = metadata.NewOutgoingContext(ctx, authorization)
	// ctx = metadata.AppendToOutgoingContext(ctx, "content-type", "bytes")
	defer cancel()

	var header metadata.MD
	_, err = c.MarkEventAsProcessed(ctx, &pb.QueueRequest{
		QueueId: uuid.New().String(),
	},
		grpc.Header(&header))
	if err != nil {
		t.Fatalf("could not register consumer group: %v", err)
	}
	t.Logf("successfully published event")
}

// GRPC : Shut a consumer down
func TestGRPCShutdownConsumer(t *testing.T) {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.Dial(gRPCServer, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewSeahorseClient(conn)

	authorization := metadata.New(map[string]string{"x-client-id": clientId})
	// contentType := metadata.New(map[string]string{"ContentType": "bytes"})
	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)

	ctx = metadata.NewOutgoingContext(ctx, authorization)
	// ctx = metadata.AppendToOutgoingContext(ctx, "content-type", "bytes")
	defer cancel()

	var header metadata.MD
	_, err = c.ShutdownConsumer(ctx, &pb.ShutdownRequest{
		ConsumerGroup: "test-consumer-group",
	},
		grpc.Header(&header))
	if err != nil {
		t.Fatalf("could not shut consumer group down: %v", err)
	}
	t.Logf("successfully shut consumer group: test-consumer-group down")
}
