// Auto generated code, at 2025-04-05T15:23:27+07:00
package std

import (
	"reflect"
	"time"
)

var valTime = map[string]reflect.Value{
	//Function(s)
	"Parse":                  reflect.ValueOf(time.Parse),
	"ParseInLocation":        reflect.ValueOf(time.ParseInLocation),
	"ParseDuration":          reflect.ValueOf(time.ParseDuration),
	"Sleep":                  reflect.ValueOf(time.Sleep),
	"NewTimer":               reflect.ValueOf(time.NewTimer),
	"After":                  reflect.ValueOf(time.After),
	"AfterFunc":              reflect.ValueOf(time.AfterFunc),
	"NewTicker":              reflect.ValueOf(time.NewTicker),
	"Tick":                   reflect.ValueOf(time.Tick),
	"Since":                  reflect.ValueOf(time.Since),
	"Until":                  reflect.ValueOf(time.Until),
	"Now":                    reflect.ValueOf(time.Now),
	"Unix":                   reflect.ValueOf(time.Unix),
	"UnixMilli":              reflect.ValueOf(time.UnixMilli),
	"UnixMicro":              reflect.ValueOf(time.UnixMicro),
	"Date":                   reflect.ValueOf(time.Date),
	"FixedZone":              reflect.ValueOf(time.FixedZone),
	"LoadLocation":           reflect.ValueOf(time.LoadLocation),
	"LoadLocationFromTZData": reflect.ValueOf(time.LoadLocationFromTZData),
	//Variables(s)
	"UTC":   reflect.ValueOf(time.UTC),
	"Local": reflect.ValueOf(time.Local),
	//Constants(s)
	"Layout":      reflect.ValueOf(time.Layout),
	"ANSIC":       reflect.ValueOf(time.ANSIC),
	"UnixDate":    reflect.ValueOf(time.UnixDate),
	"RubyDate":    reflect.ValueOf(time.RubyDate),
	"RFC822":      reflect.ValueOf(time.RFC822),
	"RFC822Z":     reflect.ValueOf(time.RFC822Z),
	"RFC850":      reflect.ValueOf(time.RFC850),
	"RFC1123":     reflect.ValueOf(time.RFC1123),
	"RFC1123Z":    reflect.ValueOf(time.RFC1123Z),
	"RFC3339":     reflect.ValueOf(time.RFC3339),
	"RFC3339Nano": reflect.ValueOf(time.RFC3339Nano),
	"Kitchen":     reflect.ValueOf(time.Kitchen),
	"Stamp":       reflect.ValueOf(time.Stamp),
	"StampMilli":  reflect.ValueOf(time.StampMilli),
	"StampMicro":  reflect.ValueOf(time.StampMicro),
	"StampNano":   reflect.ValueOf(time.StampNano),
	"DateTime":    reflect.ValueOf(time.DateTime),
	"DateOnly":    reflect.ValueOf(time.DateOnly),
	"TimeOnly":    reflect.ValueOf(time.TimeOnly),
	"January":     reflect.ValueOf(time.January),
	"February":    reflect.ValueOf(time.February),
	"March":       reflect.ValueOf(time.March),
	"April":       reflect.ValueOf(time.April),
	"May":         reflect.ValueOf(time.May),
	"June":        reflect.ValueOf(time.June),
	"July":        reflect.ValueOf(time.July),
	"August":      reflect.ValueOf(time.August),
	"September":   reflect.ValueOf(time.September),
	"October":     reflect.ValueOf(time.October),
	"November":    reflect.ValueOf(time.November),
	"December":    reflect.ValueOf(time.December),
	"Sunday":      reflect.ValueOf(time.Sunday),
	"Monday":      reflect.ValueOf(time.Monday),
	"Tuesday":     reflect.ValueOf(time.Tuesday),
	"Wednesday":   reflect.ValueOf(time.Wednesday),
	"Thursday":    reflect.ValueOf(time.Thursday),
	"Friday":      reflect.ValueOf(time.Friday),
	"Saturday":    reflect.ValueOf(time.Saturday),
	"Nanosecond":  reflect.ValueOf(time.Nanosecond),
	"Microsecond": reflect.ValueOf(time.Microsecond),
	"Millisecond": reflect.ValueOf(time.Millisecond),
	"Second":      reflect.ValueOf(time.Second),
	"Minute":      reflect.ValueOf(time.Minute),
	"Hour":        reflect.ValueOf(time.Hour),
}

var typTime = map[string]reflect.Type{
	//Struct(s)
	"ParseError": reflect.TypeOf(time.ParseError{}),
	"Timer":      reflect.TypeOf(time.Timer{}),
	"Ticker":     reflect.TypeOf(time.Ticker{}),
	"Time":       reflect.TypeOf(time.Time{}),
	"Location":   reflect.TypeOf(time.Location{}),
}
