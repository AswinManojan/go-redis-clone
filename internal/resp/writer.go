package resp

import (
	"bufio"
	"fmt"
	"io"
)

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
	switch v.Typ {
	case "array":
		var bytes []byte
		bytes = append(bytes, []byte(fmt.Sprintf("*%d\r\n", len(v.Array)))...)
		for _, val := range v.Array {
			bytes = append(bytes, val.Marshal()...)
		}
		return bytes
	case "bulk":
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v.Bulk), v.Bulk))
	case "string":
		return []byte(fmt.Sprintf("+%s\r\n", v.Str))
	case "null":
		return []byte("$-1\r\n")
	case "error":
		return []byte(fmt.Sprintf("-%s\r\n", v.Str))
	default:
		return []byte{}
	}
}
