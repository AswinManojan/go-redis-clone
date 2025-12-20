package main

import (
	"fmt"
	"net"
	"redis-clone/helper"
)

func main() {
	go helper.StartKVStore()
	listener, err := net.Listen("tcp4", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("listening failed:", err)
		return
	}
	fmt.Println("listening on port 6379")
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("accept failed:", err)
			continue
		}

		go helper.HandleConnection(conn)
	}
}
