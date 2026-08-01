# `chanctx`

Go's missing `context.Context` utilities `chan`nels.

## Summary

Go's built-in channel operations are not context aware. In many codebases, I have seen the following operations deadlock or leak Goroutines:

<details><summary>Click to expand</summary>

```go
// receive from a channel
val := <- ch

// send to a channel
ch <- val

// range over channel
for val := range ch {
	// ...
}
```

</details>

Ideally, the underlying channel would be `close`d when its underlying `context.Context` is closed, but this is easy to forget to do, or do incorrectly. Instead, it would be better if the channel operations themselves were context aware.

Thankfully, channel operations work with `select`, which is!

<details><summary>Click to expand</summary>

```go
// receive from a channel
select {
case <- ctx.Done():
	// handle cancellation
case val, ok <- ch:
	// handle !ok
	// use val
}

// send to a channel
select {
case <- ctx.Done():
	// handle cancellation
case ch <- val:
	// value sent
}

// range over channel
for {
	select {
	case <- ctx.Done():
		// handle cancellation, usually break
	case val, ok <- ch:
		// handle !ok, usually break
		// use val
	}
}
```

</details>

However, all that `select`ing can easily make simple functions look complicated, and complicated functions look unreadable.

`chanctx` aims to bridge this gap: it provides a couple simple wrappers around these operations to make them more convenient to use:

<details><summary>Click to expand</summary>

```go
// receive from a channel
val, err := chanctx.Receive(ctx, ch)
if err != nil {
	// the channel was closed, or context canceled
}

// send to a channel
if err := chanctx.Send(ctx, ch); err != nil {
	// context was cancelled
}

// range over channel
for val := range chanctx.IterReceive(ctx, ch) {
	// ...
}
```

</details>

## Usage

Add it to your project:

```sh
go get github.com/Iron-E/chanctx@latest
```

Alternatively, since this project has zero dependencies, just copy [chanctx.go](./chanctx.go) into your project.
