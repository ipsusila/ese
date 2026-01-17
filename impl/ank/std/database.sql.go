// Auto generated code, at 2026-01-16T10:24:05+07:00
// Version: 1.23.0
package std

import (
    "reflect"
    "database/sql"
)

var valDatabaseSql = map[string]reflect.Value{
    //Function(s)
    "Register": reflect.ValueOf(sql.Register),
    "Drivers":  reflect.ValueOf(sql.Drivers),
    "Named":    reflect.ValueOf(sql.Named),
    "OpenDB":   reflect.ValueOf(sql.OpenDB),
    "Open":     reflect.ValueOf(sql.Open),
    //Variables(s)
    "ErrNoRows":   reflect.ValueOf(sql.ErrNoRows),
    "ErrConnDone": reflect.ValueOf(sql.ErrConnDone),
    "ErrTxDone":   reflect.ValueOf(sql.ErrTxDone),
    //Constants(s)
    "LevelDefault":         reflect.ValueOf(sql.LevelDefault),
    "LevelReadUncommitted": reflect.ValueOf(sql.LevelReadUncommitted),
    "LevelReadCommitted":   reflect.ValueOf(sql.LevelReadCommitted),
    "LevelWriteCommitted":  reflect.ValueOf(sql.LevelWriteCommitted),
    "LevelRepeatableRead":  reflect.ValueOf(sql.LevelRepeatableRead),
    "LevelSnapshot":        reflect.ValueOf(sql.LevelSnapshot),
    "LevelSerializable":    reflect.ValueOf(sql.LevelSerializable),
    "LevelLinearizable":    reflect.ValueOf(sql.LevelLinearizable),
}

var typDatabaseSql = map[string]reflect.Type{
    //Struct(s)
    "NamedArg":    reflect.TypeFor[sql.NamedArg](),
    "TxOptions":   reflect.TypeFor[sql.TxOptions](),
    "NullString":  reflect.TypeFor[sql.NullString](),
    "NullInt64":   reflect.TypeFor[sql.NullInt64](),
    "NullInt32":   reflect.TypeFor[sql.NullInt32](),
    "NullInt16":   reflect.TypeFor[sql.NullInt16](),
    "NullByte":    reflect.TypeFor[sql.NullByte](),
    "NullFloat64": reflect.TypeFor[sql.NullFloat64](),
    "NullBool":    reflect.TypeFor[sql.NullBool](),
    "NullTime":    reflect.TypeFor[sql.NullTime](),
    "Out":         reflect.TypeFor[sql.Out](),
    "DB":          reflect.TypeFor[sql.DB](),
    "DBStats":     reflect.TypeFor[sql.DBStats](),
    "Conn":        reflect.TypeFor[sql.Conn](),
    "Tx":          reflect.TypeFor[sql.Tx](),
    "Stmt":        reflect.TypeFor[sql.Stmt](),
    "Rows":        reflect.TypeFor[sql.Rows](),
    "ColumnType":  reflect.TypeFor[sql.ColumnType](),
    "Row":         reflect.TypeFor[sql.Row](),
}
