package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	pb "demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type MultiServer struct {
	pb.UnimplementedStreamMultiServiceServer
}

var _ pb.StreamMultiServiceServer = MultiServer{}

func (s MultiServer) MultiResponse(in *pb.Request, srv pb.StreamMultiService_MultiResponseServer) error {
	slog.Info(
		"Запускаем стриминг ответа",
		"timestamp", time.Now().Format("15:04:05"),
		"format", fmt.Sprintf(" %d * [1..%d]", in.GetNum(), in.GetLimit()),
	)

	n := int64(in.GetNum())
	for i := range in.GetLimit() {
		time.Sleep(100 * time.Millisecond)

		resp := pb.Response_builder{
			Result: proto.Int64(n * int64(i+1)),
		}

		if err := srv.Send(resp.Build()); err != nil {
			return fmt.Errorf("не удалось отправить ответ: %w", err)
		}
	}

	return nil
}

func main() {
	// определяем порт для сервера
	listen, err := net.Listen("tcp", ":3200")
	if err != nil {
		slog.Error("не получилось запустить прослушивание сетевого порта", "error", err)
		os.Exit(1)
	}
	// создаём gRPC-сервер без зарегистрированной службы
	s := grpc.NewServer()
	// регистрируем сервис
	pb.RegisterStreamMultiServiceServer(s, MultiServer{})

	slog.Info("Запускаем gRPC-сервер")
	if err := s.Serve(listen); err != nil {
		slog.Error("работа сервера завершилась с ошибкой", "error", err)
		os.Exit(1)
	}
}
