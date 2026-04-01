// client.go
package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: client <id>")
		return
	}

	id := os.Args[1]

	serverAddr, _ := net.ResolveUDPAddr("udp", "178.72.155.3:9999")
	localAddr, _ := net.ResolveUDPAddr("udp", ":0")

	conn, _ := net.ListenUDP("udp", localAddr)
	defer conn.Close()

	// Регистрация на сервере
	conn.WriteToUDP([]byte(id), serverAddr)

	buf := make([]byte, 1024)

	// Получаем адрес второго клиента
	n, _, _ := conn.ReadFromUDP(buf)
	peerAddrStr := string(buf[:n])

	fmt.Println("Peer address:", peerAddrStr)

	peerAddr, _ := net.ResolveUDPAddr("udp", peerAddrStr)

	// Параллельно слушаем
	go func() {
		for {
			n, addr, _ := conn.ReadFromUDP(buf)
			fmt.Println("Received from", addr, ":", string(buf[:n]))
		}
	}()

	// Hole punching — отправляем пакеты
	for i := 0; i < 10; i++ {
		conn.WriteToUDP([]byte("ping"), peerAddr)
		time.Sleep(1 * time.Second)
	}

	// После "пробивания" — обычный чат
	for {
		conn.WriteToUDP([]byte("hello from "+id), peerAddr)
		time.Sleep(2 * time.Second)
	}
}
