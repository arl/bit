# bit - Fixed-width integers for Go
[![Go Reference](https://pkg.go.dev/badge/github.com/arl/bit.svg)](https://pkg.go.dev/github.com/arl/bit)
[![test](https://github.com/arl/bit/actions/workflows/test.yml/badge.svg)](https://github.com/arl/bit/actions/workflows/test.yml)

 - Unsigned **U1** to **U64**
 - Signed **I1** to **I64**
 - Each stored in the smallest standard `uint` or `int` type that fits.
 - Operations wrap or mask to the declared width.
 - **Clamp** saturates a wider value into range
 - **Clip** narrows by bit count
 - **Bit** and **SetBit**
 - **Bits** and **SetBits**
 - **Byte** and **SetByte**
 - **Get** reads a field as another type, which gives its width
 - **At** gives access to one bit or a range of bits, to modify them in place
 - Implements **Stringer**
 - and **fmt.Formatter** to format the canonical numeric value like a built-in integer.


```go
source.At(16, 21).Set(data.Bits(0, 5)) // bits 16 to 21 of source = bits 0 to 5 of data
source.At(16, 21).Inc()                // the other bits don't change
addr.At(15).Set(data.Bit(4) & data.Bit(0))

var rate bit.U2 = data.Get[bit.U2](0)  // bits 0 and 1, as a U2
```

Licensed under the MIT License; see [LICENSE](LICENSE).

API inspired by Ares emulator nall/primitives
