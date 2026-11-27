package resp

import "errors"

// RESP is the Redis Serialization protocol, which is used for the communication
// between Redis clients and servers. It is a simple, text-based protocol that supports
// different data types, including strings, integers, arrays, and bulk strings
/*
Client sends command suc as "SET language Go". Redis doesn't simply receive this text
A normal redis client encodes the command into RESP format and sends it to the server.

*/

// Reads the RESP encoded simple string from the data and returns the
// string, the delta, and an error if any.
// delta:- the length of the value / data that you have parsed and processed , so that if someone wants
// to read the next value, they can just skip the delta and start reading from there.

func readSimpleString(data []byte) (string, int, error) {
	// first character
	// +OK\r\n : "OK"
	pos := 1
	for ; data[pos] != '\r'; pos++ {

	}
	// get the ok
	return string(data[1:pos]), pos + 2, nil
}

// Error starts with a '-' character, followed by the error message and terminated by '\r\n'.
func readError(data []byte) (string, int, error) {
	pos := 1
	// -Error message\r\n
	for ; data[pos] != '\r'; pos++ {

	}
	return string(data[1:pos]), pos + 2, nil
}

// Integer starts with a ':' character, followed by the integer value and terminated by '\r\n'.
func readInteger(data []byte) (int64, int, error) {
	pos := 1
	value := int64(0)
	// ":1000\r\n" : 1000
	for ; data[pos] != '\r'; pos++ {
		value = value*10 + int64(data[pos]-'0') // convert the string to integer
	}
	// conver the string to integer
	return value, pos + 2, nil
}

// Bulk string starts with a '$' character, followed by the length of the string, the string itself,
// and terminated by '\r\n'. If the length is -1, it represents a null bulk string.
func readBulkString(data []byte) (string, int, error) {
	pos := 1
	// reading the length and forwarding the position
	// by the length of the integer + the first special character.
	len, delta := readLength(data[pos:])
	pos += delta
	return string(data[pos : pos+len]), pos + len + 2, nil

}
func readLength(data []byte) (int, int) {
	pos, length := 0, 0
	for pos = range data {
		b := data[pos]
		if !(b >= '0' && b <= '9') {
			return length, pos + 2 // +2 for the '\r\n' characters
		}
		length = length*10 + int(b-'0')
	}
	return 0, 0

}

// Array starts with a '*' character, followed by the number of elements in the array, and then
// the elements themselves, each encoded in RESP format. If the number of elements is -1, it represents a null array.

func readArray(data []byte) ([]interface{}, int, error) {
	pos := 1
	// reading the length and forwarding the position
	// by the length of the integer + the first special character.
	count, delta := readLength(data[pos:])
	pos += delta
	// allocate an array that will hold any type of having that many elements
	var elems []interface{} = make([]interface{}, count)
	for i := range elems {
		elem, delta, err := DecodeRESP(data[pos:])
		if err != nil {
			return nil, 0, err
		}
		elems[i] = elem
		pos += delta
	}
	return elems, pos, nil

}

// Decode takes the slice of byte and returns the actual object
func Decode(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, errors.New("Empty data")
	}
	value, _, err := DecodeRESP(data)
	return value, err
}
func DecodeRESP(data []byte) (interface{}, int, error) {
	if len(data) == 0 {
		return nil, 0, errors.New("Empty data")
	}
	switch data[0] {
	case '+':
		// simple string
		return readSimpleString(data)
	case '-':
		// error
		return readError(data)
	case ':':
		// integer
		return readInteger(data)
	case '$':
		// bulk string
		return readBulkString(data)
	case '*':
		// array
		return readArray(data)
	default:
		return nil, 0, errors.New("Invalid RESP data")
	}
}

