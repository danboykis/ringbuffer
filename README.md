# ringbuffer

A generic, zero dependency, thread-safe [ring buffer](https://en.wikipedia.org/wiki/Circular_buffer) for Go backed 
by array. I find myself implementing this over and over in different projects where this now needs to be 
a standalone library. 

## Installation

```bash
go get github.com/danboykis/ringbuffer
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/danboykis/ringbuffer"
)

func main() {
    rb, _ := ringbuffer.NewRingBuffer[int](3)

    // Push elements
    rb.Push(10)  // (0, false) — no overwrite
    rb.Push(20)  // (0, false)
    rb.Push(30)  // (0, false)

    // Buffer is full — oldest element gets overwritten
    old, overwrote := rb.Push(40)
    fmt.Println(overwrote) // true
    fmt.Println(old)       // 10

    // Peek without removing
    v, _ := rb.Peek()
    fmt.Println(v) // 20

    // Pop in FIFO order
    v, _ = rb.Pop()
    fmt.Println(v) // 20

    // Get all elements in order
    fmt.Println(rb.ToSlice()) // [30, 40]

    // Reset the buffer
    rb.Reset()
    fmt.Println(rb.IsEmpty()) // true
}
```

## License

This is free and unencumbered software released into the public domain.

Anyone is free to copy, modify, publish, use, compile, sell, or
distribute this software, either in source code form or as a compiled
binary, for any purpose, commercial or non-commercial, and by any
means.

In jurisdictions that recognize copyright laws, the author or authors
of this software dedicate any and all copyright interest in the
software to the public domain. We make this dedication for the benefit
of the public at large and to the detriment of our heirs and
successors. We intend this dedication to be an overt act of
relinquishment in perpetuity of all present and future rights to this
software under copyright law.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE AUTHORS BE LIABLE FOR ANY CLAIM, DAMAGES OR
OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
OTHER DEALINGS IN THE SOFTWARE.

For more information, please refer to <https://unlicense.org/>

