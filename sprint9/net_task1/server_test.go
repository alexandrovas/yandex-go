package main

import (
	"errors"
	"fmt"
	"math/rand"
	"net"
	"os"
	"sync"
	"testing"
	"time"
)

const (
	Port   = ":52001" // порт сервера
	MaxLen = 1024     // максимальный размер слайса
)

func calcAvg(nums []byte) (byte, error) {
	if len(nums) == 0 {
		return 0, errors.New("slice is empty")
	}

	var sum int
	for _, n := range nums {
		sum += int(n)
	}
	return byte(sum / len(nums)), nil
}

// handleConn обрабатывает запросы и вычисляет среднее арифметическое.
func handleConn(conn net.Conn) {
	// не забываем освободить ресурсы
	defer conn.Close()
	// аллокация буфера для чтения из соединения
	b := make([]byte, 1024)
	// читаем из соединения в буфер
	for {
		count, err := conn.Read(b)
		if err != nil {
			fmt.Println("Error reading:", err)
			return
		}
		fmt.Println("Received message:", b[:count])
		avg, err := calcAvg(b[:count])
		// fmt.Println("Avg:", avg)
		if err != nil {
			fmt.Println("Error avg:", err)
			return
		}
		// отвечаем респонденту
		_, err = conn.Write([]byte{avg})
		if err != nil {
			fmt.Println("Error writing:", err)
			return
		}
	}
}

// TCPServer запускает сервер и ожидает соединений.
func TCPServer(addr *net.TCPAddr) {
	addr, err := net.ResolveTCPAddr("tcp", Port)
	if err != nil {
		panic(err)
	}
	// инициализируем TCP Listener
	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		fmt.Println("Error listening:", err)
		os.Exit(1)
	}
	// не забываем закрыть
	defer l.Close()
	for {
		// принимаем запросы на соединение
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err)
			continue
		}
		// обслуживаем соединение в горутине
		go handleConn(conn)
	}
}

func TestTCPServer(t *testing.T) {
	// запускаем и тестируем сервер
	addr, err := net.ResolveTCPAddr("tcp", Port)
	if err != nil {
		panic(err)
	}
	go TCPServer(addr)
	// ожидаем запуск сервера
	time.Sleep(100 * time.Millisecond)

	rand.Seed(time.Now().UnixNano())
	var wg sync.WaitGroup
	// тестируем на 5 соединениях с 50 запросами
	wg.Add(5)
	for j := 0; j < 5; j++ {
		go func() {
			c, err := net.DialTCP("tcp", nil, addr)
			if err != nil {
				t.Error(err)
			}
			for i := 0; i < 50; i++ {
				// размер данных должен быть > 0
				length := rand.Intn(MaxLen-1) + 1
				data := make([]byte, length)
				var sum int
				for k := 0; k < length; k++ {
					v := rand.Intn(256)
					data[k] = byte(v)
					sum += v
				}
				n, err := c.Write(data)
				if err != nil || n != length {
					t.Errorf("Write error n=%d length=%d err=%v ", n, length, err)
				}
				n, err = c.Read(data)
				if err != nil || n != 1 {
					t.Errorf("Read error n=%d err=%v ", n, err)
				}
				if data[0] != byte(sum/length) {
					t.Errorf("wrong average get %d - want %d", data[0], sum/length)
				}
			}
			wg.Done()
		}()
	}
	wg.Wait()
}
