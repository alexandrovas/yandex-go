package main

import (
	// импортируем пакет со сгенерированными protobuf-файлами
	"context"
	pb "demo/proto"
	"fmt"
	"log/slog"
	"net"
	"os"
	"sort"
	"sync"

	"github.com/gogo/protobuf/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	// ...
)

// UsersServer поддерживает все необходимые методы сервера.
type UsersServer struct {
	// нужно встраивать тип pb.Unimplemented<TypeName>
	// для совместимости с будущими версиями
	pb.UnimplementedUsersServer

	// используем sync.Map для хранения пользователей
	users sync.Map
}

var _ pb.UsersServer = (*UsersServer)(nil)

// AddUser реализует интерфейс добавления пользователя.
func (s *UsersServer) AddUser(ctx context.Context, in *pb.AddUserRequest) (*pb.AddUserResponse, error) {
	var response pb.AddUserResponse

	if _, ok := s.users.LoadOrStore(in.GetUser().GetEmail(), in.GetUser()); ok {
		return nil, status.Errorf(codes.AlreadyExists, `Пользователь с email %s уже существует`, in.GetUser().GetEmail())
	}
	return &response, nil
}

// ListUsers реализует интерфейс получения списка пользователей.
func (s *UsersServer) ListUsers(ctx context.Context, in *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	var list []string

	s.users.Range(func(key, _ interface{}) bool {
		list = append(list, key.(string))
		return true
	})
	// сортируем слайс из email
	sort.Strings(list)

	offset := int(in.GetOffset())
	end := int(in.GetOffset() + in.GetLimit())
	if end > len(list) {
		end = len(list)
	}
	if offset >= end {
		offset = 0
		end = 0
	}
	response := pb.ListUsersResponse_builder{
		Count:  proto.Int32(int32(len(list))),
		Emails: list[offset:end],
	}
	return response.Build(), nil
}

// AddUser реализует интерфейс добавления пользователя.
func (s *UsersServer) GetUser(ctx context.Context, in *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	var response pb.GetUserResponse

	if user, ok := s.users.Load(in.GetEmail()); ok {
		response.SetUser(user.(*pb.User))
	} else {
		return nil, status.Errorf(codes.NotFound, `Пользователь с email %s не найден`, in.GetEmail())
	}
	return &response, nil
}

// DelUser реализует интерфейс добавления пользователя.
func (s *UsersServer) DelUser(ctx context.Context, in *pb.DelUserRequest) (*pb.DelUserResponse, error) {
	var response pb.DelUserResponse

	if _, ok := s.users.LoadAndDelete(in.GetEmail()); !ok {
		return nil, status.Errorf(codes.NotFound, `Пользователь с email %s не найден`, in.GetEmail())
	}

	return &response, nil
}

const SecretToken = "secret_token"

func unaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	var token string

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		values := md.Get("token")
		if len(values) > 0 {
			// ключ содержит слайс строк, получаем первую строку
			token = values[0]
		}
	}
	if len(token) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing token")
	}
	if token != SecretToken {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	return handler(ctx, req)
}

func main() {
	// Нужно определить порт для сервера
	listen, err := net.Listen("tcp", ":3200")
	if err != nil {
		slog.Error("ошибка при инициализации listener", "error", err)
		os.Exit(1)
	}
	// Создаем gRPC сервер без зарегистрированной службы
	s := grpc.NewServer(grpc.UnaryInterceptor(unaryInterceptor))
	// Регистрируем сервис
	pb.RegisterUsersServer(s, &UsersServer{})

	fmt.Println("сервер gRPC начал работу")
	// Получение запроса gRpc
	if err := s.Serve(listen); err != nil {
		slog.Error("ошибка при работе сервера", "error", err)
		os.Exit(1)
	}
}
