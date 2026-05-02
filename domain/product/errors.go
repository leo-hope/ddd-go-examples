package product

import "github.com/leo-hope/ddd-go/common"

type errCode struct {
	code int
	msg  string
}

func (e errCode) Code() int   { return e.code }
func (e errCode) Msg() string { return e.msg }

// ErrNotExists is returned when a product lookup finds no record.
var ErrNotExists common.ErrorCode = errCode{400001, "商品不存在"}
