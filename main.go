package main

import (
	"crud_project/config"
	"crud_project/internal/handler"
	"crud_project/internal/service"
	"crud_project/pb"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	config.EnvConfig()
	config.DatabaseConfig()
	config.MigrateConfig()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	userService := service.NewUserService()
	userHandler := handler.NewUserHandler(userService)

	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(grpcServer, userHandler)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
                                                            



                                                                                                    
          