package handler

import (
	"context"
	"crud_project/internal/models"
	"crud_project/internal/schemas"
	"crud_project/internal/service"
	"crud_project/pb"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	service service.UserService
}

func NewUserHandler(s service.UserService) *UserHandler {
	return &UserHandler{service: s}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.UserResponse, error) {
	newUser := models.User{
		Name:    req.Name,
		Surname: req.Surname,
		Age:     uint8(req.Age),
		Address: req.Address,
		Email:   req.Email,
	}

	err := h.service.CreateUser(&newUser)
	if err != nil {
		return &pb.UserResponse{
			Message: err.Error(),
		}, nil
	}

	return &pb.UserResponse{
		Message: "User created successfully",
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := h.service.GetUser(uint(req.Id))
	if err != nil {
		return nil, err
	}

	return &pb.GetUserResponse{
		User: &pb.User{
			Id:      int32(user.ID),
			Name:    user.Name,
			Surname: user.Surname,
			Age:     int32(user.Age),
			Address: user.Address,
			Email:   user.Email,
		},
	}, nil
}

func (h *UserHandler) GetUsers(ctx context.Context, req *pb.Empty) (*pb.GetUsersResponse, error) {
	users, err := h.service.GetUsers()
	if err != nil {
		return nil, err
	}

	var pbUsers []*pb.User
	for _, user := range users {
		pbUsers = append(pbUsers, &pb.User{
			Id:      int32(user.ID),
			Name:    user.Name,
			Surname: user.Surname,
			Age:     int32(user.Age),
			Address: user.Address,
			Email:   user.Email,
		})
	}

	return &pb.GetUsersResponse{
		Users: pbUsers,
	}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	age := int(req.Age)
	user := schemas.UserUpdate{
		Name:    &req.Name,
		Surname: &req.Surname,
		Age:     &age,
		Address: &req.Address,
		Email:   &req.Email,
	}

	err := h.service.UpdateUser(uint(req.Id), &user)
	if err != nil {
		return &pb.UserResponse{
			Message: err.Error(),
		}, nil
	}

	return &pb.UserResponse{
		Message: "User updated successfully",
	}, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	err := h.service.DeleteUser(uint(req.Id))
	if err != nil {
		return &pb.DeleteUserResponse{
			Message: err.Error(),
		}, nil
	}

	return &pb.DeleteUserResponse{
		Message: "User deleted successfully",
	}, nil
}
