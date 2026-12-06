package phparray

import (
	"fmt"
	"strconv"
	"strings"
)

// PrintR is print_r($value, TRUE): arrays as "Array\n(\n    [key] => value\n)\n", nested
// arrays indented by eight more spaces and followed by a blank line; true prints "1",
// false and null nothing, floats as PHP's string conversion.
func PrintR(v any) string {
	var b strings.Builder
	printR(&b, v, 0)
	return b.String()
}

func printR(b *strings.Builder, v any, indent int) {
	a, ok := v.(*Array)
	if !ok {
		b.WriteString(ScalarString(v))
		return
	}
	b.WriteString("Array\n")
	pad := strings.Repeat(" ", indent)
	b.WriteString(pad + "(\n")
	for k, x := range a.All() {
		b.WriteString(pad + "    [" + ScalarString(k) + "] => ")
		printR(b, x, indent+8)
		b.WriteString("\n")
	}
	b.WriteString(pad + ")\n")
}

// ScalarString is PHP's (string) cast of a scalar (int, float, bool, string or null).
func ScalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "1"
		}
		return ""
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return FloatString(x)
	}
	return fmt.Sprint(v)
}
