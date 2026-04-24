package durakonline

import "fmt"

type Err struct {
	Data map[string]interface{}
	Code interface{}
}

func (e *Err) Error() string {
	return fmt.Sprintf("durak error code=%v data=%v", e.Code, e.Data)
}

func newErr(data map[string]interface{}) *Err {
	return &Err{
		Data: data,
		Code: data["code"],
	}
}
