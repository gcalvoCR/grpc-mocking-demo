package mocks

import (
	"context"

	pb "github.com/gcalvocr/grpc-mocking-demo/hellopb"
)

type ServerMock struct {
	pb.UnimplementedGreeterServer
}

func (s *ServerMock) SayHello(ctx context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Bom dia " + in.GetName()}, nil
}
