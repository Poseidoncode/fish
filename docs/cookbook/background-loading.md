# Background loading

[`examples/cookbook/background-loading`](../../examples/cookbook/background-loading/main.go)
loads 40 records slowly, with a progress bar, a Cancel button and, when
it fails (`-fail`), the error and Try again.

## One rule

Only the window's goroutine touches the `ui` struct and the theme. Work
on other goroutines hands its results over and asks for a redraw.

## Handing over

Progress goes through a `fish.Value`, which locks for you; its watcher
redraws the window. The result goes through a channel with room for one
value, so the worker never blocks:

```go
u.progress.Watch(func(float32) { invalidate() })

go func() {
	items, err := u.load(ctx, u.progress.Set)
	done <- result{items, err}
	u.invalidate()
}()
```

Each frame takes the result if it came, without waiting:

```go
select {
case r := <-u.done:
	// show r.items or r.err
default:
}
```

## Cancel

Each load gets a `context.Context`. Cancel calls its cancel function and
forgets the channel, so a late result is dropped. Closing the window
cancels too.

## Tests

The tests replace the slow load with one they drive step by step, so they
check progress, success, failure with Try again, and Cancel without
sleeping. Run them with `-race`.
