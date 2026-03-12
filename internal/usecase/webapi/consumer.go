package webapi

import (
	"context"
	"flag"
	"time"

	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/models"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	pb "persianblack.com/seahorse/pkg/grpcserver"
)

func (api *SeahorseWebApi) SendConsumerEvent(request *models.ConsumerEvents, fields log.Fields) error {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.Dial(request.Server, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.WithFields(fields).WithError(err).Error("did not connect")
	}
	defer conn.Close()
	c := pb.NewSeahorseClient(conn)

	authorization := metadata.New(map[string]string{"x-client-id": api.config.Auth.ClientId})
	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(api.config.GRPC.DefaultTimeout)*time.Second)

	ctx = metadata.NewOutgoingContext(ctx, authorization)
	// ctx = metadata.AppendToOutgoingContext(ctx, "content-type", "bytes")
	defer cancel()

	var header metadata.MD
	_, err = c.ConsumeEvent(ctx, &pb.ConsumeRequest{
		Id:      request.ID.String(),
		Topic:   request.TopicName,
		Message: request.Message,
	},
		grpc.Header(&header))
	if err != nil {
		log.WithFields(fields).WithError(err).Error("could not send event to consumer")
	}
	log.WithFields(fields).Info("successfully sent event to consumer")
	return err
}
