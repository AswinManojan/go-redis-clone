package main

import (
	"fmt"
	"net"
	"redis-clone/internal/command"
	"redis-clone/internal/server"
)

func main() {
	go command.StartKVStore() // initializing the map to store the value and later will be used to perform operations as per command

	listener, err := net.Listen("tcp4", "0.0.0.0:6379") // listening to localhost port 6379
	if err != nil {
		fmt.Println("listening failed:", err)
		return
	}
	fmt.Println("listening on port 6379")
	defer listener.Close()

	for {
		conn, err := listener.Accept() // accepting the connections
		if err != nil {
			fmt.Println("accept failed:", err)
			continue
		}

		go server.HandleConnection(conn) // handling the connections
	}
}
