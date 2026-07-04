package main

import (
	"context"
	"fmt"
	"log"
	"net"

	errorsv1 "github.com/iostate/grpc-shared-errors/gen/go/errors/v1"
	usersv1 "github.com/iostate/grpc-shared-errors/gen/go/users/v1"
	"github.com/iostate/grpc-shared-errors/internal/grperr"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

type usersServer struct {
	usersv1.UnimplementedUsersServiceServer
}

func (s *usersServer) GetUser(_ context.Context, req *usersv1.GetUserRequest) (*usersv1.GetUserResponse, error) {
	if req.GetId() == "" {
		return nil, grperr.New(
			errorsv1.ErrorCode_INVALID_ID,
			codes.InvalidArgument,
			"",
			nil,
		)
	}

	if req.GetId() != "user-1" {
		return nil, grperr.New(
			errorsv1.ErrorCode_USER_NOT_FOUND,
			codes.NotFound,
			"",
			map[string]string{"user_id": req.GetId()},
		)
	}

	return &usersv1.GetUserResponse{
		Id:    "user-1",
		Email: "demo@example.com",
		Name:  "Demo User",
	}, nil
}

func (s *usersServer) Login(_ context.Context, req *usersv1.LoginRequest) (*usersv1.LoginResponse, error) {
	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, grperr.New(
			errorsv1.ErrorCode_INVALID_REQUEST_BODY,
			codes.InvalidArgument,
			"",
			nil,
		)
	}

	if req.GetEmail() != "demo@example.com" || req.GetPassword() != "secret" {
		return nil, grperr.New(
			errorsv1.ErrorCode_INVALID_EMAIL_OR_PASSWORD,
			codes.Unauthenticated,
			"",
			nil,
		)
	}

	return &usersv1.LoginResponse{Token: "demo-token"}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	usersv1.RegisterUsersServiceServer(s, &usersServer{})

	fmt.Println("gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
