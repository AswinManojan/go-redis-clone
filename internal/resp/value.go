package resp

type Value struct { // struct used for handling the RESP request
	Typ   string
	Str   string
	Bulk  string
	Array []Value
}
