// Auto generated code, at 2025-04-05T15:23:27+07:00
package std

import (
	"bufio"
	"reflect"
)

var valBufio = map[string]reflect.Value{
	//Function(s)
	"NewReaderSize": reflect.ValueOf(bufio.NewReaderSize),
	"NewReader":     reflect.ValueOf(bufio.NewReader),
	"NewWriterSize": reflect.ValueOf(bufio.NewWriterSize),
	"NewWriter":     reflect.ValueOf(bufio.NewWriter),
	"NewReadWriter": reflect.ValueOf(bufio.NewReadWriter),
	"NewScanner":    reflect.ValueOf(bufio.NewScanner),
	"ScanBytes":     reflect.ValueOf(bufio.ScanBytes),
	"ScanRunes":     reflect.ValueOf(bufio.ScanRunes),
	"ScanLines":     reflect.ValueOf(bufio.ScanLines),
	"ScanWords":     reflect.ValueOf(bufio.ScanWords),
	//Variables(s)
	"ErrInvalidUnreadByte": reflect.ValueOf(bufio.ErrInvalidUnreadByte),
	"ErrInvalidUnreadRune": reflect.ValueOf(bufio.ErrInvalidUnreadRune),
	"ErrBufferFull":        reflect.ValueOf(bufio.ErrBufferFull),
	"ErrNegativeCount":     reflect.ValueOf(bufio.ErrNegativeCount),
	"ErrTooLong":           reflect.ValueOf(bufio.ErrTooLong),
	"ErrNegativeAdvance":   reflect.ValueOf(bufio.ErrNegativeAdvance),
	"ErrAdvanceTooFar":     reflect.ValueOf(bufio.ErrAdvanceTooFar),
	"ErrBadReadCount":      reflect.ValueOf(bufio.ErrBadReadCount),
	"ErrFinalToken":        reflect.ValueOf(bufio.ErrFinalToken),
	//Constants(s)
	"MaxScanTokenSize": reflect.ValueOf(bufio.MaxScanTokenSize),
}

var typBufio = map[string]reflect.Type{
	//Struct(s)
	"Reader":     reflect.TypeOf(bufio.Reader{}),
	"Writer":     reflect.TypeOf(bufio.Writer{}),
	"ReadWriter": reflect.TypeOf(bufio.ReadWriter{}),
	"Scanner":    reflect.TypeOf(bufio.Scanner{}),
}
