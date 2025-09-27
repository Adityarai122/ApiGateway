package main

import (
	"context"
	"fmt"
	"net"

	proto "github.com/aditya/unaryProject/protoc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	proto.UnimplementedExampleServer
}

func main() {
	lis, err := net.Listen("tcp", ":9001")
	if err != nil {
		fmt.Println("Failed to listen:", err)
	}
	srv := grpc.NewServer()
	proto.RegisterExampleServer(srv, &server{})
	reflection.Register(srv)
	fmt.Println("Server is running on port 9001")
	if err := srv.Serve(lis); err != nil {
		fmt.Println("Failed to serve:", err)
	}
}

func (c *server) ServerReply(ctx context.Context, req *proto.HelloRequest) (*proto.HelloResponse, error) {
	fmt.Printf("ServerReply invoked with request: %+v\n", req)
	return &proto.HelloResponse{
		Message: "i am adiya from payment server",
	}, nil
}
