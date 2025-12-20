package helper

import (
	"fmt"
	"io"
	"net"
)

var CommandsQueue = make(chan Command, 1024)

type Command struct {
	cmd      Value
	resultCh chan Value
}

func HandleConnection(conn net.Conn) {
	resp := NewReader(conn)
	writer := NewWriter(conn)
	for {
		commands, err := resp.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("error while reading: ", err)
			return
		}
		replyChan := make(chan Value, 1)
		CommandsQueue <- Command{
			cmd:      commands,
			resultCh: replyChan,
		}

		res := <-replyChan
		if err := writer.Write(res); err != nil {
			fmt.Println("write error:", err)
			return
		}
	}
}
