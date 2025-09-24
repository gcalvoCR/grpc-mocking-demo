package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/gcalvocr/grpc-mocking-demo/hellopb"
	pb "github.com/gcalvocr/grpc-mocking-demo/hellopb"
	"github.com/gcalvocr/grpc-mocking-demo/mocks"
	"github.com/gcalvocr/grpc-mocking-demo/testhelpers"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func Test_SayHello(t *testing.T) {
	address, conn, cleanup := testhelpers.StartTestGRPCServer(t, func(s *grpc.Server) {
		hellopb.RegisterGreeterServer(s, &mocks.ServerMock{})
	})
	defer cleanup()

	client := pb.NewGreeterClient(conn)

	in := &pb.HelloRequest{
		Name: "Gabriel",
	}

	// Real test without making call
	response, err := client.SayHello(context.Background(), in)
	require.NoError(t, err)
	require.Equal(t, response.Message, "Bom dia Gabriel")

	fmt.Println("The server run in the following address:", address)

}
