package helper

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

const (
	STRING  = '+'
	ERROR   = '-'
	INTEGER = ':'
	BULK    = '$'
	ARRAY   = '*'
)

type Value struct {
	typ   string
	str   string
	num   int
	bulk  string
	array []Value
}

type Resp struct {
	reader *bufio.Reader
}

func NewReader(rd io.Reader) *Resp {
	return &Resp{reader: bufio.NewReader(rd)}
}

func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch _type {
	case BULK:
		return r.readBulk()
	case ARRAY:
		return r.readArray()
	default:
		fmt.Printf("Unknown type: %v", string(_type))
		return Value{}, nil
	}
}

func (r *Resp) readBulk() (Value, error) {
	v := Value{}
	v.typ = "bulk"
	len, _, err := r.readInteger()
	if err != nil {
		return Value{}, err
	}
	buf := make([]byte, len)
	_, err = io.ReadFull(r.reader, buf)
	if err != nil {
		return Value{}, err
	}
	v.bulk = string(buf)
	_, _, err = r.readLine()
	return v, nil
}

func (r *Resp) readArray() (Value, error) {
	v := Value{}
	v.typ = "array"

	len, _, err := r.readInteger()
	if err != nil {
		return Value{}, err
	}

	v.array = make([]Value, 0, len)
	for i := 0; i < len; i++ {
		val, err := r.Read()
		if err != nil {
			return Value{}, err
		}
		v.array = append(v.array, val)
	}
	return v, nil
}

func (r *Resp) readLine() (line []byte, n int, err error) {
	for {
		b, err := r.reader.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		n += 1
		line = append(line, b)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	return line[:len(line)-2], n, nil
}

func (r *Resp) readInteger() (int, int, error) {
	line, n, err := r.readLine()
	if err != nil {
		return 0, 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, n, err
	}
	return int(i64), n, nil
}

func StartKVStore() {
	var redisMap = make(map[string]string)
	for val := range CommandsQueue {
		var res Value
		if val.cmd.typ != "array" {
			val.resultCh <- Value{typ: "string", str: "FAIL"}
			continue
		}
		switch val.cmd.array[0].bulk {
		case "PING":
			res = Value{typ: "string", str: "PONG"}
		case "SET":
			if len(val.cmd.array) < 3 {
				res = Value{typ: "string", str: "SETFAILED"}
			} else {
				redisMap[val.cmd.array[1].bulk] = val.cmd.array[2].bulk
				res = Value{typ: "string", str: "SETOK"}
			}
		case "GET":
			if len(val.cmd.array) < 2 {
				res = Value{typ: "string", str: "GETFAILED"}
			} else {
				if value, ok := redisMap[val.cmd.array[1].bulk]; ok {
					res = Value{typ: "bulk", bulk: value}
				} else {
					res = Value{typ: "string", str: "NOTFOUND"}
				}
			}
		default:
			res = Value{
				typ: "error",
				str: fmt.Sprintf("ERR unknown command '%s'", val.cmd.array[0].bulk),
			}
		}
		val.resultCh <- res
	}
}

type Writer struct {
	writer *bufio.Writer
}

func NewWriter(rd io.Writer) *Writer {
	return &Writer{writer: bufio.NewWriter(rd)}
}

func (w *Writer) Write(res Value) error {
	bytes := res.Marshal()
	if _, err := w.writer.Write(bytes); err != nil {
		return err
	}
	return w.writer.Flush()
}

func (v Value) Marshal() []byte {
	switch v.typ {
	case "array":
		var bytes []byte
		bytes = append(bytes, []byte(fmt.Sprintf("*%d\r\n", len(v.array)))...)
		for _, val := range v.array {
			bytes = append(bytes, val.Marshal()...)
		}
		return bytes
	case "bulk":
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v.bulk), v.bulk))
	case "string":
		return []byte(fmt.Sprintf("+%s\r\n", v.str))
	case "null":
		return []byte("$-1\r\n")
	case "error":
		return []byte(fmt.Sprintf("-%s\r\n", v.str))
	default:
		return []byte{}
	}
}
