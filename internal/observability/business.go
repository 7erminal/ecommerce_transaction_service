package observability

import (
	"context"
	"strconv"
)

// BusinessID permits opaque identifiers, never arbitrary provider text. Dots are
// allowed because existing business IDs use YYMMDD.shortuuid.HHMMSS. These IDs
// do not enter the trace context and are never used for auth or idempotency.
func BusinessID(value any) string {
	var s string
	switch v := value.(type) {
	case string:
		s = v
	case int64:
		s = strconv.FormatInt(v, 10)
	case int:
		s = strconv.Itoa(v)
	default:
		return ""
	}
	if len(s) > 128 {
		return ""
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return ""
		}
	}
	return s
}

func Mutation(ctx context.Context, event, key string, id any, err error) {
	if err != nil {
		Logger(ctx).Error(event, key, BusinessID(id), "outcome", "failure")
		return
	}
	Logger(ctx).Info(event, key, BusinessID(id), "outcome", "success")
}

// DatabaseLogger replaces mysql's independent stderr logger. Driver error text
// may include parameters/credentials and therefore must not be forwarded.
type DatabaseLogger struct{}

func (DatabaseLogger) Print(...any) { Logger(context.Background()).Error("database_driver_error") }
