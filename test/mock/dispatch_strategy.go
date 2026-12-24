package mock

import (
	"github.com/cmd-stream/cmd-stream-go/core"
	"github.com/cmd-stream/cmd-stream-go/group"
	"github.com/ymz-ncnk/mok"
)

type (
	NextFn[T any] func(cmd core.Cmd[T]) (client group.Client[T], id group.ClientID)
	GetFn[T any]  func(id group.ClientID) (client group.Client[T], ok bool)
	LenFn         func() int
	CloseFn       func() error
)

func NewDispatchStrategy[T any]() DispatchStrategy[T] {
	return DispatchStrategy[T]{Mock: mok.New("DispatchStrategy")}
}

type DispatchStrategy[T any] struct {
	*mok.Mock
}

func (m DispatchStrategy[T]) RegisterNextN(n int, fn NextFn[T]) DispatchStrategy[T] {
	m.RegisterN("Next", n, fn)
	return m
}

func (m DispatchStrategy[T]) RegisterNext(fn NextFn[T]) DispatchStrategy[T] {
	m.Register("Next", fn)
	return m
}

func (m DispatchStrategy[T]) RegisterGetN(n int, fn GetFn[T]) DispatchStrategy[T] {
	m.RegisterN("Get", n, fn)
	return m
}

func (m DispatchStrategy[T]) RegisterGet(fn GetFn[T]) DispatchStrategy[T] {
	m.Register("Get", fn)
	return m
}

func (m DispatchStrategy[T]) RegisterLenN(n int, fn LenFn) DispatchStrategy[T] {
	m.RegisterN("Len", n, fn)
	return m
}

func (m DispatchStrategy[T]) RegisterLen(fn LenFn) DispatchStrategy[T] {
	m.Register("Len", fn)
	return m
}

func (m DispatchStrategy[T]) RegisterDoneN(n int, fn DoneFn) DispatchStrategy[T] {
	m.RegisterN("Done", n, fn)
	return m
}

func (m DispatchStrategy[T]) RegisterDone(fn DoneFn) DispatchStrategy[T] {
	m.Register("Done", fn)
	return m
}

func (m DispatchStrategy[T]) RegisterCloseN(n int, fn CloseFn) DispatchStrategy[T] {
	m.RegisterN("Close", n, fn)
	return m
}

func (m DispatchStrategy[T]) RegisterClose(fn CloseFn) DispatchStrategy[T] {
	m.Register("Close", fn)
	return m
}

func (m DispatchStrategy[T]) RegisterErrorN(n int, fn ErrorFn) DispatchStrategy[T] {
	m.RegisterN("Error", n, fn)
	return m
}

func (m DispatchStrategy[T]) RegisterError(fn ErrorFn) DispatchStrategy[T] {
	m.Register("Error", fn)
	return m
}

func (m DispatchStrategy[T]) Next(cmd core.Cmd[T]) (client group.Client[T], id group.ClientID) {
	vals, err := m.Call("Next", cmd)
	if err != nil {
		panic(err)
	}
	client = vals[0].(group.Client[T])
	id = vals[1].(group.ClientID)
	return
}

func (m DispatchStrategy[T]) Get(id group.ClientID) (client group.Client[T], ok bool) {
	vals, err := m.Call("Get", id)
	if err != nil {
		panic(err)
	}
	client = vals[0].(group.Client[T])
	ok = vals[1].(bool)
	return
}

func (m DispatchStrategy[T]) Len() int {
	vals, err := m.Call("Len")
	if err != nil {
		panic(err)
	}
	return vals[0].(int)
}

func (m DispatchStrategy[T]) Done() <-chan struct{} {
	vals, err := m.Call("Done")
	if err != nil {
		panic(err)
	}
	return vals[0].(<-chan struct{})
}

func (m DispatchStrategy[T]) Close() error {
	vals, err := m.Call("Close")
	if err != nil {
		panic(err)
	}
	err, _ = vals[0].(error)
	return err
}

func (m DispatchStrategy[T]) Error() error {
	vals, err := m.Call("Error")
	if err != nil {
		panic(err)
	}
	err, _ = vals[0].(error)
	return err
}
