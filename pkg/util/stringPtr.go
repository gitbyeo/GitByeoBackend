package util

import "fmt"

func ToStringPtr(v interface{}) *string {
	if v == nil {
		return nil
	}
	str := fmt.Sprintf("%v", v)
	if str == "" || str == "<nil>" {
		return nil
	}
	return &str
}
