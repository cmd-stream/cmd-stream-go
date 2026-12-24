package group_test

import (
	"testing"
	"time"

	"github.com/cmd-stream/cmd-stream-go/core"
	grp "github.com/cmd-stream/cmd-stream-go/group"
	asserterror "github.com/ymz-ncnk/assert/error"
)

type dummyClient struct {
	id   int
	done chan struct{}
}

func (c dummyClient) Send(cmd core.Cmd[int], results chan<- core.AsyncResult) (seq core.Seq, n int, err error) {
	return 0, 0, nil
}
func (c dummyClient) SendWithDeadline(deadline time.Time, cmd core.Cmd[int], results chan<- core.AsyncResult) (seq core.Seq, n int, err error) {
	return 0, 0, nil
}
func (c dummyClient) Has(seq core.Seq) bool { return false }
func (c dummyClient) Forget(seq core.Seq)   {}
func (c dummyClient) Error() error          { return nil }
func (c dummyClient) Close() error          { return nil }
func (c dummyClient) Done() <-chan struct{} { return c.done }

func TestRoundRobinStrategy(t *testing.T) {
	var (
		testCases = []struct {
			elem  int
			index int64
		}{
			{elem: 5, index: 0},
			{elem: 10, index: 1},
			{elem: 15, index: 2},
			{elem: 5, index: 0},
			{elem: 10, index: 1},
			{elem: 15, index: 2},
			{elem: 5, index: 0},
			{elem: 10, index: 1},
			{elem: 15, index: 2},
		}
		ch = make(chan struct{})
	)
	close(ch)

	var (
		clients = []grp.Client[int]{
			dummyClient{id: 5, done: ch},
			dummyClient{id: 10, done: ch},
			dummyClient{id: 15, done: ch},
		}
		s = grp.NewRoundRobinStrategy(clients)
	)
	for i := range 9 {
		e, index := s.Next(nil)
		asserterror.Equal(t, e.(dummyClient).id, testCases[i].elem)
		asserterror.Equal(t, index, grp.ClientID(testCases[i].index))
	}
}
