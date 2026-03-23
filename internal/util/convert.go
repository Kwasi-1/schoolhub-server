package util

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func Float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	n.Scan(fmt.Sprintf("%f", f))
	return n
}

func NumericToFloat64(n pgtype.Numeric) float64 {
	f, _ := n.Float64Value()
	return f.Float64
}

func StringToText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func TextToString(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}

func MarshalJSONB(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func UnmarshalJSONB(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

func PgUUIDToUUID(pg uuid.UUID) uuid.UUID {
	return pg
}

func PgTypeUUIDToUUID(pg pgtype.UUID) uuid.UUID {
	if !pg.Valid {
		return [16]byte{}
	}
	return pg.Bytes
}

func UUIDToPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: u != uuid.Nil}
}

func Int32Value(i *int32) int32 {
	if i == nil {
		return 0
	}
	return *i
}

func StringPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
