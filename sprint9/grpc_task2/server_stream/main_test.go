package main

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"testing"

	pb "demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestMultiServer(t *testing.T) {
	// устанавливаем соединение с сервером
	conn, err := grpc.NewClient(":3200", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		conn.Close()
	})

	// создаём клиент для чтения потока
	client := pb.NewStreamMultiServiceClient(conn)

	tests := []struct {
		num   int32
		limit int32
	}{
		{18, 12},
		{100, 7},
		{25, 10},
		// дополнительно проверяем для случайных чисел
		{rand.Int31(), rand.Int31n(50)},
		{rand.Int31(), rand.Int31n(50)},
		{rand.Int31(), rand.Int31n(50)},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("num: %d, limit: %d", tc.num, tc.limit), func(t *testing.T) {
			t.Parallel()

			req := pb.Request_builder{
				Num:   &tc.num,
				Limit: &tc.limit,
			}

			stream, err := client.MultiResponse(
				context.Background(),
				req.Build(),
			)
			if err != nil {
				t.Errorf("не удалось создать клиент: %v", err)
				return
			}

			var actual int64
			for {
				resp, err := stream.Recv()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Errorf("ошибка при чтении стрима от сервера: %v", err)
					return
				}
				actual += resp.GetResult()
			}

			var expected int64
			initialNum := int64(tc.num)
			var i int64
			for i = 1; i <= int64(tc.limit); i++ {
				expected += initialNum * i
			}

			if expected != actual {
				t.Errorf(`ожидается %d, получено %d`, expected, actual)
				return
			}
		})
	}
}
