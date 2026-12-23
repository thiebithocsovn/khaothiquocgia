//go:build !windows

package may

import "errors"

const CoTuongLua = false

var errTuongLua = errors.New("chỉ có trên Windows")

func XinMoTuongLua() error { return errTuongLua }

func MoTuongLua() error { return errTuongLua }
