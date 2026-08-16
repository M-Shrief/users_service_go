package utils

import "fmt"

// It's used to add typing for a value with type interface{} but it's actually a []string
//
// Mainly used to get permissions []string from JWT claim
func InterfaceToStringSlice(input interface{}) ([]string, error) {
	list := input.([]interface{})
	result := make([]string, len(list))
	for i, v := range list {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("element at index %d is not a string: %T", i, v)
		}
		result[i] = s
	}
	return result, nil
}

// Used to convert a slice of strings to a slice of enums
func StringSliceToEnumSlice[T ~string](input []string) []T {
	// [T ~string]: This constraint ensures T can be string or any custom type
	// based on string (like type MyEnum string).
	// It prevents using the function with non-string types (like int enums)
	// where direct string casting wouldn't work.
	result := make([]T, len(input))
	for i, s := range input {
		result[i] = T(s)
	}
	return result
}

// Used to convert a slice of strings to a slice of enums
func EnumSliceToStringSlice[T ~string](input []T) []string {
	// [T ~string]: This constraint ensures T can be string or any custom type
	// based on string (like type MyEnum string).
	// It prevents using the function with non-string types (like int enums)
	// where direct string casting wouldn't work.
	result := make([]string, len(input))
	for i, s := range input {
		result[i] = string(s)
	}
	return result
}
