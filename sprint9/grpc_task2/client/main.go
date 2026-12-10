package main

import (
	context "context"
	pb "demo/proto"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gogo/protobuf/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	ctx := context.Background()

	// Устанавливаем соединение с сервером
	conn, err := grpc.NewClient(`:3200`, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("ошибка при установлении соединения с сервером", "error", err)
		os.Exit(1)
	}
	defer conn.Close()
	c := pb.NewUsersClient(conn)

	// функция, в которой будем отправлять сообщения
	if err := SendUsersRequests(ctx, c); err != nil {
		slog.Error("ошибка при работе клиента", "error", err)
		os.Exit(1)
	}
}

func SendUsersRequests(ctx context.Context, c pb.UsersClient) error {
	// набор тестовых данных
	users := []*pb.User_builder{
		{Name: proto.String("Сергей"), Email: proto.String("serge@example.com"), Sex: pb.User_MALE.Enum()},
		{Name: proto.String("Света"), Email: proto.String("sveta@example.com"), Sex: pb.User_FEMALE.Enum()},
		{Name: proto.String("Денис"), Email: proto.String("den@example.com"), Sex: pb.User_MALE.Enum()},
		// при добавлении этой записи должна вернуться ошибка:
		// пользователь с email sveta@example.com уже существует
		{Name: proto.String("Sveta"), Email: proto.String("sveta@example.com"), Sex: pb.User_FEMALE.Enum()},
	}
	for _, user := range users {
		// добавляем пользователей
		_, err := c.AddUser(ctx, pb.AddUserRequest_builder{
			User: user.Build(),
		}.Build())
		if err != nil {
			slog.Error("не удалось выполнить запрос на добавление пользователя", "error", err)
		}
		// if resp.GetError() != "" {
		// 	slog.Info("Ошибка при добавлении пользователя", "error", resp.GetError())
		// }
	}

	// удаляем одного из пользователей
	_, err := c.DelUser(ctx, pb.DelUserRequest_builder{
		Email: proto.String("serge@example.com"),
	}.Build())
	if err != nil {
		slog.Error("не удалось выполнить запрос на удаление пользователя", "error", err)
	}
	// if resp.GetError() != "" {
	// 	slog.Info("Ошибка при удалении пользователя", "error", resp.GetError())
	// }

	// получаем информацию о пользователях
	// во втором случае должна вернуться ошибка:
	// пользователь с email serge@example.com не найден
	for _, userEmail := range []string{"sveta@example.com", "serge@example.com"} {
		getUserCtx, cancelGetUserCtx := context.WithTimeout(ctx, 200*time.Millisecond)
		defer cancelGetUserCtx()
		user, err := getUser(getUserCtx, c, userEmail)
		if err != nil {
			slog.Error("Не удалось получить информацию о пользователе", "error", err)
			continue
		}
		slog.Info("Получена информация о пользователе", "user", user)
	}

	// получаем список email'ов пользователей
	emails, err := c.ListUsers(ctx, pb.ListUsersRequest_builder{
		Offset: proto.Int32(0),
		Limit:  proto.Int32(100),
	}.Build())
	if err != nil {
		slog.Error("не удалось получить список email'ов пользователей", "error", err)
	}
	slog.Info("Получен список email'ов пользователей", "total_count", emails.GetCount(), "emails", emails.GetEmails())

	return nil
}

func getUser(ctx context.Context, c pb.UsersClient, email string) (*pb.User, error) {
	resp, err := c.GetUser(ctx, pb.GetUserRequest_builder{
		Email: proto.String(email),
	}.Build())

	if err != nil {
		grpcStatus, ok := status.FromError(err)
		if !ok {
			// не получилось распарсить ошибку
			return nil, fmt.Errorf("ошибка при получении информации о пользователе: %w", err)
		}
		if grpcStatus.Code() == codes.NotFound {
			return nil, fmt.Errorf("пользователь с email %q не найден", email)
		}
		if grpcStatus.Code() == codes.DeadlineExceeded {
			return nil, errors.New("истек контекст выполнения запроса")
		}

		return nil, fmt.Errorf(
			"сервер ответил ошибкой на запрос о получении информации о пользователе: %q (код %d)",
			grpcStatus.Message(),
			grpcStatus.Code(),
		)
	}

	return resp.GetUser(), nil
}
