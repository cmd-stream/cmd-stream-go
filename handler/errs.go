package handler

import "errors"

var ErrMaxConnAge = errors.New("connection reached max age")
