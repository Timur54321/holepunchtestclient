// get_public.go - клиент запрашивает у relay свой публичный адрес
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/peerstore"
	"github.com/multiformats/go-multiaddr"
)

const publicIPProtocol = "/publicIPProtocol/1.0.0"

func main() {
	// Адрес relay на VPS
	relayAddr := "/ip4/178.72.155.3/tcp/4001/p2p/12D3KooWLZktjcnZ9Njexgq1iJy321YxxyvqL5F3LAs7ysguB18b"

	// Создаем хост
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
		libp2p.EnableRelay(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer h.Close()

	// Подключаемся к relay
	relayMA, _ := multiaddr.NewMultiaddr(relayAddr)
	relayInfo, _ := peer.AddrInfoFromP2pAddr(relayMA)

	h.Peerstore().AddAddrs(relayInfo.ID, relayInfo.Addrs, peerstore.PermanentAddrTTL)

	ctx := context.Background()
	if err := h.Connect(ctx, *relayInfo); err != nil {
		log.Fatal(err)
	}

	// Отправляем запрос relay на получение нашего публичного адреса
	stream, err := h.NewStream(ctx, relayInfo.ID, publicIPProtocol)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	// Relay вернет наш публичный адрес
	buf := make([]byte, 1024)
	n, err := stream.Read(buf)
	if err != nil {
		log.Fatal(err)
	}

	publicAddr := string(buf[:n])
	fmt.Printf("\nMy public address: %s\n", publicAddr)
}
