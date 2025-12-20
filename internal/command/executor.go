package command

import (
	"fmt"
	"redis-clone/internal/resp"
	"redis-clone/internal/server"
)

func StartKVStore() {
	var redisMap = make(map[string]string)  // KV store
	for val := range server.CommandsQueue { // handling the commands
		var res resp.Value
		if val.Cmd.Typ != "array" {
			val.ResultCh <- resp.Value{Typ: "string", Str: "FAIL"}
			continue
		}
		switch val.Cmd.Array[0].Bulk {
		case "PING":
			res = resp.Value{Typ: "string", Str: "PONG"}
		case "SET":
			if len(val.Cmd.Array) < 3 {
				res = resp.Value{Typ: "string", Str: "SETFAILED"}
			} else {
				redisMap[val.Cmd.Array[1].Bulk] = val.Cmd.Array[2].Bulk
				res = resp.Value{Typ: "string", Str: "SETOK"}
			}
		case "GET":
			if len(val.Cmd.Array) < 2 {
				res = resp.Value{Typ: "string", Str: "GETFAILED"}
			} else {
				if value, ok := redisMap[val.Cmd.Array[1].Bulk]; ok {
					res = resp.Value{Typ: "bulk", Bulk: value}
				} else {
					res = resp.Value{Typ: "string", Str: "NOTFOUND"}
				}
			}
		default:
			res = resp.Value{
				Typ: "error",
				Str: fmt.Sprintf("ERR unknown command '%s'", val.Cmd.Array[0].Bulk),
			}
		}
		val.ResultCh <- res // sending response back through result channel
	}
}
