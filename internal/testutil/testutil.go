// internal/testutil/testutil.go
package testutil

// StringPtr creates a pointer to a string value
func StringPtr(s string) *string {
	return &s
}

// Int64Ptr creates a pointer to an int64 value
func Int64Ptr(i int64) *int64 {
	return &i
}
