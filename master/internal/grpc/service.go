package grpc

import (
	"context"

	pb "github.com/Ayush-Vish/CloudSync/proto"
)

type CloudSyncService struct {
	pb.UnimplementedCloudSyncServer
}

func (s *CloudSyncService) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingReply, error) {
	return &pb.PingReply{
		Message: "Pong from grpc Server ",
	}, nil
}

func (s *CloudSyncService) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{
		Message: "Hello " + req.Name + " from grpc Server ",
	}, nil
}
