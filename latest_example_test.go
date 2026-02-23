package syncutil_test

import (
	"context"
	"fmt"
	"time"

	"cirello.io/syncutil"
)

func ExampleTakeLatest() {
	gotMsg := make(chan string, 1)
	lf := syncutil.TakeLatest(func(ctx context.Context, msg string) {
		time.Sleep(1 * time.Second)
		if ctx.Err() != nil {
			return
		}
		gotMsg <- msg
	})
	lf.Send("hello 1")
	lf.Send("hello 2")
	lf.Send("hello 3")
	lf.Send("hello 4")
	lf.Send("hello 5")
	fmt.Println(<-gotMsg)
	// Output:
	// hello 5
}
