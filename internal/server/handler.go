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
	resp := respdir.NewReader(conn)   // creating reader to read the client request
	writer := respdir.NewWriter(conn) // creating writer to write back to the client as response
	for {
		commands, err := resp.Read() // Value object returned after parsing the RESP request
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("error while reading: ", err)
			return
		}
		replyChan := make(chan respdir.Value, 1) // initializing a channel to get the response after performing the operations as provided in the command
		CommandsQueue <- Command{                // sending the commands for processing
			Cmd:      commands,
			ResultCh: replyChan, // passing the channel to get the response for writing back
		}

		res := <-replyChan                        // storing the RESP response after performing the operation
		if err := writer.Write(res); err != nil { // writing it back as reponse
			fmt.Println("write error:", err)
			return
		}
	}
}
