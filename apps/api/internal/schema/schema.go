// Package schema is a small validator for request input. It answers with the
// first failing field and a message written for a person, in the same words the
// site's forms and API clients already rely on.
package schema

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Undefined marks a key that was not sent, as opposed to one sent as null.
type undefined struct{}

// Undefined is the value a schema receives for an absent key.
var Undefined any = undefined{}

// IsUndefined reports whether v marks an absent key.
func IsUndefined(v any) bool { _, ok := v.(undefined); return ok }

// Issue is one validation failure.
type Issue struct {
	Path []string
	Msg  string
}

// Message renders "field: message", using fallback when there is no field.
func (i *Issue) Message(fallback string) string {
	if len(i.Path) == 0 {
		return fallback + ": " + i.Msg
	}
	return strings.Join(i.Path, ".") + ": " + i.Msg
}

func fail(format string, a ...any) *Issue { return &Issue{Msg: fmt.Sprintf(format, a...)} }

// Schema checks a value and returns its cleaned form.
type Schema func(v any) (any, *Issue)

func typeName(v any) string {
	switch v.(type) {
	case undefined:
		return "undefined"
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64, int, int64:
		return "number"
	case []any:
		return "array"
	default:
		return "object"
	}
}

func wrongType(want string, v any) *Issue {
	if IsUndefined(v) {
		return fail("Required")
	}
	return fail("Expected %s, received %s", want, typeName(v))
}

// Len counts characters the way browsers do (UTF-16 units).
func Len(s string) int { return len(utf16.Encode([]rune(s))) }

// Trim removes surrounding whitespace, including a byte-order mark.
func Trim(s string) string { return strings.TrimFunc(s, isJSSpace) }

func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// StrRule is one check on a string.
type StrRule func(string) (string, *Issue)

// Str is a string passing every rule. The first failure is reported.
func Str(rules ...StrRule) Schema {
	return func(v any) (any, *Issue) {
		s, ok := v.(string)
		if !ok {
			return nil, wrongType("string", v)
		}
		for _, r := range rules {
			var iss *Issue
			if s, iss = r(s); iss != nil {
				return nil, iss
			}
		}
		return s, nil
	}
}

func or(msg []string, def string) string {
	if len(msg) > 0 {
		return msg[0]
	}
	return def
}

// Trimmed trims before the rules after it run.
func Trimmed(s string) (string, *Issue) { return Trim(s), nil }

// Min requires at least n characters.
func Min(n int, msg ...string) StrRule {
	return func(s string) (string, *Issue) {
		if Len(s) < n {
			return "", fail("%s", or(msg, fmt.Sprintf("String must contain at least %d character(s)", n)))
		}
		return s, nil
	}
}

// Max allows at most n characters.
func Max(n int, msg ...string) StrRule {
	return func(s string) (string, *Issue) {
		if Len(s) > n {
			return "", fail("%s", or(msg, fmt.Sprintf("String must contain at most %d character(s)", n)))
		}
		return s, nil
	}
}

// Match requires the pattern.
func Match(re *regexp.Regexp, msg ...string) StrRule {
	return func(s string) (string, *Issue) {
		if !re.MatchString(s) {
			return "", fail("%s", or(msg, "Invalid"))
		}
		return s, nil
	}
}

var emailRe = regexp.MustCompile(`(?i)^[A-Z0-9_'+\-.]*[A-Z0-9_+-]@([A-Z0-9][A-Z0-9\-]*\.)+[A-Z]{2,}$`)

// Email requires something shaped like an address.
func Email(msg string) StrRule {
	return func(s string) (string, *Issue) {
		if strings.HasPrefix(s, ".") || strings.Contains(s, "..") || !emailRe.MatchString(s) {
			return "", fail("%s", msg)
		}
		return s, nil
	}
}

// Check runs a custom test on a string.
func Check(ok func(string) bool, msg func(string) string) StrRule {
	return func(s string) (string, *Issue) {
		if !ok(s) {
			return "", fail("%s", msg(s))
		}
		return s, nil
	}
}

// Text is a trimmed string of at most max characters.
func Text(max int, more ...StrRule) Schema {
	return Str(append([]StrRule{Trimmed, tooLong(max)}, more...)...)
}

func tooLong(max int) StrRule { return Max(max, fmt.Sprintf("Must be %d characters or fewer", max)) }

// OptText is optional text; blank and absent both become nil. Null is refused.
func OptText(max int) Schema {
	inner := Text(max)
	return func(v any) (any, *Issue) {
		if IsUndefined(v) {
			return nil, nil
		}
		if v == nil {
			return nil, fail("Invalid input")
		}
		return blankToNil(inner(v))
	}
}

// NullText is OptText that also accepts null.
func NullText(max int) Schema {
	inner := Text(max)
	return func(v any) (any, *Issue) {
		if IsUndefined(v) || v == nil {
			return nil, nil
		}
		if _, ok := v.(string); !ok {
			return nil, fail("Invalid input")
		}
		return blankToNil(inner(v))
	}
}

func blankToNil(v any, iss *Issue) (any, *Issue) {
	if iss != nil {
		return nil, iss
	}
	if v == "" {
		return nil, nil
	}
	return v, nil
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// DateRule requires YYYY-MM-DD.
func DateRule(msg ...string) StrRule { return Match(dateRe, msg...) }

// OptDate is an optional YYYY-MM-DD; blank becomes nil.
func OptDate(allowNull bool, msg ...string) Schema {
	inner := Str(Trimmed, DateRule(msg...))
	return func(v any) (any, *Issue) {
		if IsUndefined(v) || v == "" || (allowNull && v == nil) {
			return nil, nil
		}
		if _, ok := v.(string); !ok {
			return nil, fail("Invalid input")
		}
		return inner(v)
	}
}

// Enum accepts one of the options. With a message, every failure uses it.
func Enum(options []string, msg ...string) Schema {
	return func(v any) (any, *Issue) {
		s, ok := v.(string)
		for _, o := range options {
			if ok && s == o {
				return s, nil
			}
		}
		if len(msg) > 0 {
			return nil, fail("%s", msg[0])
		}
		if IsUndefined(v) {
			return nil, fail("Required")
		}
		want := "'" + strings.Join(options, "' | '") + "'"
		if !ok {
			return nil, fail("Expected %s, received %s", want, typeName(v))
		}
		return nil, fail("Invalid enum value. Expected %s, received '%s'", want, s)
	}
}

// Bool is a strict boolean.
func Bool(v any) (any, *Issue) {
	if b, ok := v.(bool); ok {
		return b, nil
	}
	return nil, wrongType("boolean", v)
}

// Truthy coerces anything to a boolean by JavaScript's rules, which is what the
// admin forms send ("" is false, any other string is true).
func Truthy(v any) (any, *Issue) {
	switch t := v.(type) {
	case undefined, nil:
		return false, nil
	case bool:
		return t, nil
	case string:
		return t != "", nil
	case float64:
		return t != 0 && !math.IsNaN(t), nil
	}
	return true, nil
}

// Number holds the limits for a numeric field.
type Number struct {
	Int            bool
	Min, Max       *float64
	Positive       bool
	Coerce         bool
	IntMsg, MinMsg string
	MaxMsg         string
}

// F is a pointer to a limit.
func F(f float64) *float64 { return &f }

// Num checks a number; ints come back as int64, others as float64.
func Num(n Number) Schema {
	return func(v any) (any, *Issue) {
		var f float64
		switch t := v.(type) {
		case float64:
			f = t
		default:
			if !n.Coerce {
				return nil, wrongType("number", v)
			}
			f = toNumber(v)
		}
		if math.IsNaN(f) {
			return nil, fail("Expected number, received nan")
		}
		if n.Int && (f != math.Trunc(f) || math.IsInf(f, 0)) {
			return nil, fail("%s", or(nonEmpty(n.IntMsg), "Expected integer, received float"))
		}
		if n.Positive && f <= 0 {
			return nil, fail("%s", or(nonEmpty(n.MinMsg), "Number must be greater than 0"))
		}
		if n.Min != nil && f < *n.Min {
			return nil, fail("%s", or(nonEmpty(n.MinMsg), "Number must be greater than or equal to "+num(*n.Min)))
		}
		if n.Max != nil && f > *n.Max {
			return nil, fail("%s", or(nonEmpty(n.MaxMsg), "Number must be less than or equal to "+num(*n.Max)))
		}
		if n.Int {
			return int64(f), nil
		}
		return f, nil
	}
}

func num(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

func toNumber(v any) float64 {
	switch t := v.(type) {
	case nil:
		return 0
	case bool:
		if t {
			return 1
		}
		return 0
	case string:
		s := Trim(t)
		if s == "" {
			return 0
		}
		if strings.ContainsAny(s, "_pPnN") && s != "Infinity" {
			return math.NaN()
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return math.NaN()
		}
		return f
	}
	return math.NaN()
}

// ID is a positive whole number, usually from a path.
func ID() Schema { return Num(Number{Coerce: true, Int: true, Positive: true}) }

// Opt lets a key be absent; the result is then nil.
func Opt(s Schema) Schema {
	return func(v any) (any, *Issue) {
		if IsUndefined(v) {
			return nil, nil
		}
		return s(v)
	}
}

// Nullish lets a key be absent or null; the result is then nil.
func Nullish(s Schema) Schema {
	return func(v any) (any, *Issue) {
		if IsUndefined(v) || v == nil {
			return nil, nil
		}
		return s(v)
	}
}

// Default supplies a value for an absent key.
func Default(s Schema, def any) Schema {
	return func(v any) (any, *Issue) {
		if IsUndefined(v) {
			return def, nil
		}
		return s(v)
	}
}

// Array is a list whose every item passes. min 0 means no minimum.
func Array(item Schema, min int, minMsg string) Schema {
	return func(v any) (any, *Issue) {
		list, ok := v.([]any)
		if !ok {
			return nil, wrongType("array", v)
		}
		if len(list) < min {
			return nil, fail("%s", minMsg)
		}
		out := make([]any, len(list))
		for i, it := range list {
			o, iss := item(it)
			if iss != nil {
				iss.Path = append([]string{strconv.Itoa(i)}, iss.Path...)
				return nil, iss
			}
			out[i] = o
		}
		return out, nil
	}
}

// Any accepts everything.
func Any(v any) (any, *Issue) { return v, nil }

// Record accepts any object.
func Record(v any) (any, *Issue) {
	if m, ok := v.(map[string]any); ok {
		return m, nil
	}
	return nil, wrongType("object", v)
}

// Field is one key of an object.
type Field struct {
	Key    string
	Schema Schema
}

// Object checks its fields in order and drops unknown keys. Absent optional
// keys are left out of the result, so callers can tell "not sent" from "null".
func Object(fields ...Field) Schema {
	return func(v any) (any, *Issue) {
		in, ok := v.(map[string]any)
		if !ok {
			return nil, wrongType("object", v)
		}
		out := make(Values, len(fields))
		for _, f := range fields {
			raw, sent := in[f.Key]
			if !sent {
				raw = Undefined
			}
			o, iss := f.Schema(raw)
			if iss != nil {
				iss.Path = append([]string{f.Key}, iss.Path...)
				return nil, iss
			}
			if !sent && o == nil {
				continue
			}
			out[f.Key] = o
		}
		return out, nil
	}
}

// Values is a checked object.
type Values map[string]any

// Has reports whether the key was sent (or defaulted).
func (v Values) Has(k string) bool { _, ok := v[k]; return ok }

// Str returns the string at k, or "".
func (v Values) Str(k string) string { s, _ := v[k].(string); return s }

// StrPtr returns the string at k, or nil.
func (v Values) StrPtr(k string) *string {
	if s, ok := v[k].(string); ok {
		return &s
	}
	return nil
}

// Int returns the whole number at k, or 0.
func (v Values) Int(k string) int64 { n, _ := v[k].(int64); return n }

// IntPtr returns the whole number at k, or nil.
func (v Values) IntPtr(k string) *int64 {
	if n, ok := v[k].(int64); ok {
		return &n
	}
	return nil
}

// FloatPtr returns the number at k, or nil.
func (v Values) FloatPtr(k string) *float64 {
	if n, ok := v[k].(float64); ok {
		return &n
	}
	return nil
}

// Bool returns the boolean at k.
func (v Values) Bool(k string) bool { b, _ := v[k].(bool); return b }

// Obj returns the nested object at k.
func (v Values) Obj(k string) Values { o, _ := v[k].(Values); return o }

// List returns the list at k.
func (v Values) List(k string) []any { l, _ := v[k].([]any); return l }

// Strings returns the list of strings at k.
func (v Values) Strings(k string) []string {
	out := []string{}
	for _, it := range v.List(k) {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
