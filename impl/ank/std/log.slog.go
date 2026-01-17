// Auto generated code, at 2025-04-05T15:23:27+07:00
package std

import (
	"log/slog"
	"reflect"
)

var valLogSlog = map[string]reflect.Value{
	//Function(s)
	"String":            reflect.ValueOf(slog.String),
	"Int64":             reflect.ValueOf(slog.Int64),
	"Int":               reflect.ValueOf(slog.Int),
	"Uint64":            reflect.ValueOf(slog.Uint64),
	"Float64":           reflect.ValueOf(slog.Float64),
	"Bool":              reflect.ValueOf(slog.Bool),
	"Time":              reflect.ValueOf(slog.Time),
	"Duration":          reflect.ValueOf(slog.Duration),
	"Group":             reflect.ValueOf(slog.Group),
	"Any":               reflect.ValueOf(slog.Any),
	"NewJSONHandler":    reflect.ValueOf(slog.NewJSONHandler),
	"SetLogLoggerLevel": reflect.ValueOf(slog.SetLogLoggerLevel),
	"Default":           reflect.ValueOf(slog.Default),
	"SetDefault":        reflect.ValueOf(slog.SetDefault),
	"New":               reflect.ValueOf(slog.New),
	"With":              reflect.ValueOf(slog.With),
	"NewLogLogger":      reflect.ValueOf(slog.NewLogLogger),
	"Debug":             reflect.ValueOf(slog.Debug),
	"DebugContext":      reflect.ValueOf(slog.DebugContext),
	"Info":              reflect.ValueOf(slog.Info),
	"InfoContext":       reflect.ValueOf(slog.InfoContext),
	"Warn":              reflect.ValueOf(slog.Warn),
	"WarnContext":       reflect.ValueOf(slog.WarnContext),
	"Error":             reflect.ValueOf(slog.Error),
	"ErrorContext":      reflect.ValueOf(slog.ErrorContext),
	"Log":               reflect.ValueOf(slog.Log),
	"LogAttrs":          reflect.ValueOf(slog.LogAttrs),
	"NewRecord":         reflect.ValueOf(slog.NewRecord),
	"NewTextHandler":    reflect.ValueOf(slog.NewTextHandler),
	"StringValue":       reflect.ValueOf(slog.StringValue),
	"IntValue":          reflect.ValueOf(slog.IntValue),
	"Int64Value":        reflect.ValueOf(slog.Int64Value),
	"Uint64Value":       reflect.ValueOf(slog.Uint64Value),
	"Float64Value":      reflect.ValueOf(slog.Float64Value),
	"BoolValue":         reflect.ValueOf(slog.BoolValue),
	"TimeValue":         reflect.ValueOf(slog.TimeValue),
	"DurationValue":     reflect.ValueOf(slog.DurationValue),
	"GroupValue":        reflect.ValueOf(slog.GroupValue),
	"AnyValue":          reflect.ValueOf(slog.AnyValue),
	//Constants(s)
	"TimeKey":       reflect.ValueOf(slog.TimeKey),
	"LevelKey":      reflect.ValueOf(slog.LevelKey),
	"MessageKey":    reflect.ValueOf(slog.MessageKey),
	"SourceKey":     reflect.ValueOf(slog.SourceKey),
	"LevelDebug":    reflect.ValueOf(slog.LevelDebug),
	"LevelInfo":     reflect.ValueOf(slog.LevelInfo),
	"LevelWarn":     reflect.ValueOf(slog.LevelWarn),
	"LevelError":    reflect.ValueOf(slog.LevelError),
	"KindAny":       reflect.ValueOf(slog.KindAny),
	"KindBool":      reflect.ValueOf(slog.KindBool),
	"KindDuration":  reflect.ValueOf(slog.KindDuration),
	"KindFloat64":   reflect.ValueOf(slog.KindFloat64),
	"KindInt64":     reflect.ValueOf(slog.KindInt64),
	"KindString":    reflect.ValueOf(slog.KindString),
	"KindTime":      reflect.ValueOf(slog.KindTime),
	"KindUint64":    reflect.ValueOf(slog.KindUint64),
	"KindGroup":     reflect.ValueOf(slog.KindGroup),
	"KindLogValuer": reflect.ValueOf(slog.KindLogValuer),
}

var typLogSlog = map[string]reflect.Type{
	//Struct(s)
	"Attr":           reflect.TypeOf(slog.Attr{}),
	"HandlerOptions": reflect.TypeOf(slog.HandlerOptions{}),
	"JSONHandler":    reflect.TypeOf(slog.JSONHandler{}),
	"LevelVar":       reflect.TypeOf(slog.LevelVar{}),
	"Logger":         reflect.TypeOf(slog.Logger{}),
	"Record":         reflect.TypeOf(slog.Record{}),
	"Source":         reflect.TypeOf(slog.Source{}),
	"TextHandler":    reflect.TypeOf(slog.TextHandler{}),
	"Value":          reflect.TypeOf(slog.Value{}),
}
