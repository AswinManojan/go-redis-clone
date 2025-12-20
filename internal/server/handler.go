package server

import (
	"fmt"
	"io"
	"net"
	respdir "redis-clone/internal/resp"
)

var CommandsQueue = make(chan Command, 1024)

type Command struct {
	Cmd      respdir.Value
	ResultCh chan respdir.Value
}

func HandleConnection(conn net.Conn) {
	resp := respdir.NewReader(conn)
	writer := respdir.NewWriter(conn)
	for {
		commands, err := resp.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("error while reading: ", err)
			return
		}
		replyChan := make(chan respdir.Value, 1)
		CommandsQueue <- Command{
			Cmd:      commands,
			ResultCh: replyChan,
		}

		res := <-replyChan
		if err := writer.Write(res); err != nil {
			fmt.Println("write error:", err)
			return
		}
	}
}
