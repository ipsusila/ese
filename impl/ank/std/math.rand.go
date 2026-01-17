// Auto generated code, at 2025-04-05T15:23:27+07:00
package std

import (
	"math/rand"
	"reflect"
)

var valMathRand = map[string]reflect.Value{
	//Function(s)
	"NewSource":   reflect.ValueOf(rand.NewSource),
	"New":         reflect.ValueOf(rand.New),
	"Int63":       reflect.ValueOf(rand.Int63),
	"Uint32":      reflect.ValueOf(rand.Uint32),
	"Uint64":      reflect.ValueOf(rand.Uint64),
	"Int31":       reflect.ValueOf(rand.Int31),
	"Int":         reflect.ValueOf(rand.Int),
	"Int63n":      reflect.ValueOf(rand.Int63n),
	"Int31n":      reflect.ValueOf(rand.Int31n),
	"Intn":        reflect.ValueOf(rand.Intn),
	"Float64":     reflect.ValueOf(rand.Float64),
	"Float32":     reflect.ValueOf(rand.Float32),
	"Perm":        reflect.ValueOf(rand.Perm),
	"Shuffle":     reflect.ValueOf(rand.Shuffle),
	"Read":        reflect.ValueOf(rand.Read),
	"NormFloat64": reflect.ValueOf(rand.NormFloat64),
	"ExpFloat64":  reflect.ValueOf(rand.ExpFloat64),
	"NewZipf":     reflect.ValueOf(rand.NewZipf),
}

var typMathRand = map[string]reflect.Type{
	//Struct(s)
	"Rand": reflect.TypeOf(rand.Rand{}),
	"Zipf": reflect.TypeOf(rand.Zipf{}),
}
