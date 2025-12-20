package resp

type Value struct {
	Typ   string
	Str   string
	Num   int
	Bulk  string
	Array []Value
}
