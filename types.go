// Generated Code; DO NOT EDIT.

package bit

import (
	"fmt"
	"strconv"
	"unsafe"
)

// U1 is an 1-bit unsigned integer.
type U1 uint8

// AsU1 returns a U1 representing v reduced to 1 bits.
func AsU1[Int Integer](v Int) U1 { return U1.cast(U1(v)) }

func (U1) nbits() int          { return 1 }
func (U1) width() (w [1]uint8) { return }
func (u U1) mask() U1          { return 0x1 }
func (u U1) cast() U1          { return u & u.mask() }

// Set assigns v reduced to 1 bits to u.
func (u *U1) Set[Int Integer](v Int) U1 { *u = U1(v).cast(); return *u }

// Add returns u+o reduced to 1 bits.
func (u U1) Add[Int Integer](o Int) U1 { return U1.cast(u + U1(o)) }

// Sub returns u-o reduced to 1 bits.
func (u U1) Sub[Int Integer](o Int) U1 { return U1.cast(u - U1(o)) }

// Inc returns u+1 reduced to 1 bits.
func (u U1) Inc() U1 { return U1.cast(u + 1) }

// Dec returns u-1 reduced to 1 bits.
func (u U1) Dec() U1 { return U1.cast(u - 1) }

// Mul returns u*o reduced to 1 bits.
func (u U1) Mul[Int Integer](o Int) U1 { return U1.cast(u * U1(o)) }

// Div returns u divided by o.
func (u U1) Div(o U1) U1 { return U1.cast(u / o) }

// Mod returns u modulo o.
func (u U1) Mod(o U1) U1 { return U1.cast(u % o) }

// And returns u&o reduced to 1 bits.
func (u U1) And[Int Integer](o Int) U1 { return U1.cast(u & U1(o)) }

// Or returns u|o reduced to 1 bits.
func (u U1) Or[Int Integer](o Int) U1 { return U1.cast(u | U1(o)) }

// Xor returns u^o reduced to 1 bits.
func (u U1) Xor[Int Integer](o Int) U1 { return U1.cast(u ^ U1(o)) }

// Shr returns u>>o reduced to 1 bits.
func (u U1) Shr[Int Integer](o Int) U1 { return U1.cast(u >> o) }

// Shl returns u<<o reduced to 1 bits.
func (u U1) Shl[Int Integer](o Int) U1 { return U1.cast(u << o) }

// Not returns bitwise complement of u reduced to 1 bits.
func (u U1) Not() U1 { return U1.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U1) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U1) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U1 value.
func (u U1) Signed() I1 { return I1.cast(I1(u)) }

// Clamp returns value saturated into the representable range of U1.
func (u U1) Clamp[Int Integer](value Int) U1 {
	return U1(min(uint64(max(value, 0)), 0x1))
}

// Clip masks u to a bits-wide low field.
func (u U1) Clip(bits int) U1 {
	m := U1(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U1) Bit(index int) U1 {
	if index < 0 {
		index = 1 + index
	}
	return (u >> U1(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U1) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 1 + index
	}
	bit := U1(1) << U1(index)
	*u = U1.cast((*u &^ bit) | ((U1(v) & 1) << U1(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U1) Bits(lo, hi int) U1 {
	p := 1
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U1((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U1(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U1) SetBits[Int Integer](lo, hi int, v Int) {
	p := 1
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U1((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U1.cast((*u &^ mask) | ((U1(v) << U1(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U1) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 1 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U1) At(lo int, hi ...int) Range[U1] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 1 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 1 + last
		}
	}
	return Range[U1]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (u U1) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U1) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 1 + lo
	}
	mask := U1(uint64(0xff) << lo)
	*u = U1.cast((*u &^ mask) | ((U1(v) << uint(lo)) & mask))
}

// I1 is an 1-bit signed integer in two's complement.
type I1 int8

// AsI1 returns a I1 representing v reduced to 1 bits.
func AsI1[Int Integer](v Int) I1 { return I1.cast(I1(v)) }

func (I1) nbits() int          { return 1 }
func (I1) width() (w [1]uint8) { return }
func (i I1) cast() I1          { return i << 7 >> 7 }

// Set assigns v reduced to 1 bits to u.
func (i *I1) Set[Int Integer](v Int) I1 { *i = I1(v).cast(); return *i }

// Add returns i+o reduced to 1 bits.
func (i I1) Add[Int Integer](o Int) I1 { return I1.cast(i + I1(o)) }

// Sub returns i-o reduced to 1 bits.
func (i I1) Sub[Int Integer](o Int) I1 { return I1.cast(i - I1(o)) }

// Inc returns i+1 reduced to 1 bits.
func (i I1) Inc() I1 { return I1.cast(i + 1) }

// Dec returns i-1 reduced to 1 bits.
func (i I1) Dec() I1 { return I1.cast(i - 1) }

// Mul returns i*o reduced to 1 bits.
func (i I1) Mul[Int Integer](o Int) I1 { return I1.cast(i * I1(o)) }

// Div returns i divided by o.
func (i I1) Div(o I1) I1 { return I1.cast(i / o) }

// Mod returns i modulo o.
func (i I1) Mod(o I1) I1 { return I1.cast(i % o) }

// And returns i&o reduced to 1 bits.
func (i I1) And[Int Integer](o Int) I1 { return I1.cast(i & I1(o)) }

// Or returns i|o reduced to 1 bits.
func (i I1) Or[Int Integer](o Int) I1 { return I1.cast(i | I1(o)) }

// Xor returns i^o reduced to 1 bits.
func (i I1) Xor[Int Integer](o Int) I1 { return I1.cast(i ^ I1(o)) }

// Shr returns i>>o reduced to 1 bits.
func (i I1) Shr[Int Integer](o Int) I1 { return I1.cast(i >> o) }

// Shl returns i<<o reduced to 1 bits.
func (i I1) Shl[Int Integer](o Int) I1 { return I1.cast(i << o) }

// Not returns bitwise complement of i reduced to 1 bits.
func (i I1) Not() I1 { return I1.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I1) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I1) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U1 bit pattern.
func (i I1) Unsigned() U1 { return U1.cast(U1(i)) }

// Clamp returns value saturated into the representable range of I1.
func (i I1) Clamp[Int Integer](value Int) I1 {
	if value < 0 {
		return I1(max(int64(value), -1))
	}
	return I1(min(uint64(value), 0x0))
}

// Clip masks i to a bits-wide low field and sign-extends to 1 bits.
func (i I1) Clip(bits int) I1 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I1(uint64(i)&m^b) - I1(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I1) Bit(index int) I1 {
	if index < 0 {
		index = 1 + index
	}
	return (i >> I1(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I1) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 1 + index
	}
	bit := I1(1) << I1(index)
	*i = I1.cast((*i &^ bit) | ((I1(v) & 1) << I1(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I1) Bits(lo, hi int) I1 {
	p := 1
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I1((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I1(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I1) SetBits[Int Integer](lo, hi int, v Int) {
	p := 1
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I1((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I1.cast((*i &^ mask) | ((I1(v) << I1(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I1) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 1 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I1) At(lo int, hi ...int) Range[I1] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 1 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 1 + last
		}
	}
	return Range[I1]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (i I1) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I1) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 1 + lo
	}
	mask := I1(uint64(0xff) << lo)
	*i = I1.cast((*i &^ mask) | ((I1(v) << uint(lo)) & mask))
}

// U2 is an 2-bit unsigned integer.
type U2 uint8

// AsU2 returns a U2 representing v reduced to 2 bits.
func AsU2[Int Integer](v Int) U2 { return U2.cast(U2(v)) }

func (U2) nbits() int          { return 2 }
func (U2) width() (w [2]uint8) { return }
func (u U2) mask() U2          { return 0x3 }
func (u U2) cast() U2          { return u & u.mask() }

// Set assigns v reduced to 2 bits to u.
func (u *U2) Set[Int Integer](v Int) U2 { *u = U2(v).cast(); return *u }

// Add returns u+o reduced to 2 bits.
func (u U2) Add[Int Integer](o Int) U2 { return U2.cast(u + U2(o)) }

// Sub returns u-o reduced to 2 bits.
func (u U2) Sub[Int Integer](o Int) U2 { return U2.cast(u - U2(o)) }

// Inc returns u+1 reduced to 2 bits.
func (u U2) Inc() U2 { return U2.cast(u + 1) }

// Dec returns u-1 reduced to 2 bits.
func (u U2) Dec() U2 { return U2.cast(u - 1) }

// Mul returns u*o reduced to 2 bits.
func (u U2) Mul[Int Integer](o Int) U2 { return U2.cast(u * U2(o)) }

// Div returns u divided by o.
func (u U2) Div(o U2) U2 { return U2.cast(u / o) }

// Mod returns u modulo o.
func (u U2) Mod(o U2) U2 { return U2.cast(u % o) }

// And returns u&o reduced to 2 bits.
func (u U2) And[Int Integer](o Int) U2 { return U2.cast(u & U2(o)) }

// Or returns u|o reduced to 2 bits.
func (u U2) Or[Int Integer](o Int) U2 { return U2.cast(u | U2(o)) }

// Xor returns u^o reduced to 2 bits.
func (u U2) Xor[Int Integer](o Int) U2 { return U2.cast(u ^ U2(o)) }

// Shr returns u>>o reduced to 2 bits.
func (u U2) Shr[Int Integer](o Int) U2 { return U2.cast(u >> o) }

// Shl returns u<<o reduced to 2 bits.
func (u U2) Shl[Int Integer](o Int) U2 { return U2.cast(u << o) }

// Not returns bitwise complement of u reduced to 2 bits.
func (u U2) Not() U2 { return U2.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U2) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U2) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U2 value.
func (u U2) Signed() I2 { return I2.cast(I2(u)) }

// Clamp returns value saturated into the representable range of U2.
func (u U2) Clamp[Int Integer](value Int) U2 {
	return U2(min(uint64(max(value, 0)), 0x3))
}

// Clip masks u to a bits-wide low field.
func (u U2) Clip(bits int) U2 {
	m := U2(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U2) Bit(index int) U2 {
	if index < 0 {
		index = 2 + index
	}
	return (u >> U2(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U2) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 2 + index
	}
	bit := U2(1) << U2(index)
	*u = U2.cast((*u &^ bit) | ((U2(v) & 1) << U2(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U2) Bits(lo, hi int) U2 {
	p := 2
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U2((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U2(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U2) SetBits[Int Integer](lo, hi int, v Int) {
	p := 2
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U2((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U2.cast((*u &^ mask) | ((U2(v) << U2(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U2) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 2 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U2) At(lo int, hi ...int) Range[U2] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 2 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 2 + last
		}
	}
	return Range[U2]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (u U2) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U2) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 2 + lo
	}
	mask := U2(uint64(0xff) << lo)
	*u = U2.cast((*u &^ mask) | ((U2(v) << uint(lo)) & mask))
}

// I2 is an 2-bit signed integer in two's complement.
type I2 int8

// AsI2 returns a I2 representing v reduced to 2 bits.
func AsI2[Int Integer](v Int) I2 { return I2.cast(I2(v)) }

func (I2) nbits() int          { return 2 }
func (I2) width() (w [2]uint8) { return }
func (i I2) cast() I2          { return i << 6 >> 6 }

// Set assigns v reduced to 2 bits to u.
func (i *I2) Set[Int Integer](v Int) I2 { *i = I2(v).cast(); return *i }

// Add returns i+o reduced to 2 bits.
func (i I2) Add[Int Integer](o Int) I2 { return I2.cast(i + I2(o)) }

// Sub returns i-o reduced to 2 bits.
func (i I2) Sub[Int Integer](o Int) I2 { return I2.cast(i - I2(o)) }

// Inc returns i+1 reduced to 2 bits.
func (i I2) Inc() I2 { return I2.cast(i + 1) }

// Dec returns i-1 reduced to 2 bits.
func (i I2) Dec() I2 { return I2.cast(i - 1) }

// Mul returns i*o reduced to 2 bits.
func (i I2) Mul[Int Integer](o Int) I2 { return I2.cast(i * I2(o)) }

// Div returns i divided by o.
func (i I2) Div(o I2) I2 { return I2.cast(i / o) }

// Mod returns i modulo o.
func (i I2) Mod(o I2) I2 { return I2.cast(i % o) }

// And returns i&o reduced to 2 bits.
func (i I2) And[Int Integer](o Int) I2 { return I2.cast(i & I2(o)) }

// Or returns i|o reduced to 2 bits.
func (i I2) Or[Int Integer](o Int) I2 { return I2.cast(i | I2(o)) }

// Xor returns i^o reduced to 2 bits.
func (i I2) Xor[Int Integer](o Int) I2 { return I2.cast(i ^ I2(o)) }

// Shr returns i>>o reduced to 2 bits.
func (i I2) Shr[Int Integer](o Int) I2 { return I2.cast(i >> o) }

// Shl returns i<<o reduced to 2 bits.
func (i I2) Shl[Int Integer](o Int) I2 { return I2.cast(i << o) }

// Not returns bitwise complement of i reduced to 2 bits.
func (i I2) Not() I2 { return I2.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I2) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I2) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U2 bit pattern.
func (i I2) Unsigned() U2 { return U2.cast(U2(i)) }

// Clamp returns value saturated into the representable range of I2.
func (i I2) Clamp[Int Integer](value Int) I2 {
	if value < 0 {
		return I2(max(int64(value), -2))
	}
	return I2(min(uint64(value), 0x1))
}

// Clip masks i to a bits-wide low field and sign-extends to 2 bits.
func (i I2) Clip(bits int) I2 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I2(uint64(i)&m^b) - I2(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I2) Bit(index int) I2 {
	if index < 0 {
		index = 2 + index
	}
	return (i >> I2(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I2) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 2 + index
	}
	bit := I2(1) << I2(index)
	*i = I2.cast((*i &^ bit) | ((I2(v) & 1) << I2(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I2) Bits(lo, hi int) I2 {
	p := 2
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I2((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I2(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I2) SetBits[Int Integer](lo, hi int, v Int) {
	p := 2
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I2((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I2.cast((*i &^ mask) | ((I2(v) << I2(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I2) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 2 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I2) At(lo int, hi ...int) Range[I2] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 2 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 2 + last
		}
	}
	return Range[I2]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (i I2) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I2) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 2 + lo
	}
	mask := I2(uint64(0xff) << lo)
	*i = I2.cast((*i &^ mask) | ((I2(v) << uint(lo)) & mask))
}

// U3 is an 3-bit unsigned integer.
type U3 uint8

// AsU3 returns a U3 representing v reduced to 3 bits.
func AsU3[Int Integer](v Int) U3 { return U3.cast(U3(v)) }

func (U3) nbits() int          { return 3 }
func (U3) width() (w [3]uint8) { return }
func (u U3) mask() U3          { return 0x7 }
func (u U3) cast() U3          { return u & u.mask() }

// Set assigns v reduced to 3 bits to u.
func (u *U3) Set[Int Integer](v Int) U3 { *u = U3(v).cast(); return *u }

// Add returns u+o reduced to 3 bits.
func (u U3) Add[Int Integer](o Int) U3 { return U3.cast(u + U3(o)) }

// Sub returns u-o reduced to 3 bits.
func (u U3) Sub[Int Integer](o Int) U3 { return U3.cast(u - U3(o)) }

// Inc returns u+1 reduced to 3 bits.
func (u U3) Inc() U3 { return U3.cast(u + 1) }

// Dec returns u-1 reduced to 3 bits.
func (u U3) Dec() U3 { return U3.cast(u - 1) }

// Mul returns u*o reduced to 3 bits.
func (u U3) Mul[Int Integer](o Int) U3 { return U3.cast(u * U3(o)) }

// Div returns u divided by o.
func (u U3) Div(o U3) U3 { return U3.cast(u / o) }

// Mod returns u modulo o.
func (u U3) Mod(o U3) U3 { return U3.cast(u % o) }

// And returns u&o reduced to 3 bits.
func (u U3) And[Int Integer](o Int) U3 { return U3.cast(u & U3(o)) }

// Or returns u|o reduced to 3 bits.
func (u U3) Or[Int Integer](o Int) U3 { return U3.cast(u | U3(o)) }

// Xor returns u^o reduced to 3 bits.
func (u U3) Xor[Int Integer](o Int) U3 { return U3.cast(u ^ U3(o)) }

// Shr returns u>>o reduced to 3 bits.
func (u U3) Shr[Int Integer](o Int) U3 { return U3.cast(u >> o) }

// Shl returns u<<o reduced to 3 bits.
func (u U3) Shl[Int Integer](o Int) U3 { return U3.cast(u << o) }

// Not returns bitwise complement of u reduced to 3 bits.
func (u U3) Not() U3 { return U3.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U3) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U3) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U3 value.
func (u U3) Signed() I3 { return I3.cast(I3(u)) }

// Clamp returns value saturated into the representable range of U3.
func (u U3) Clamp[Int Integer](value Int) U3 {
	return U3(min(uint64(max(value, 0)), 0x7))
}

// Clip masks u to a bits-wide low field.
func (u U3) Clip(bits int) U3 {
	m := U3(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U3) Bit(index int) U3 {
	if index < 0 {
		index = 3 + index
	}
	return (u >> U3(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U3) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 3 + index
	}
	bit := U3(1) << U3(index)
	*u = U3.cast((*u &^ bit) | ((U3(v) & 1) << U3(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U3) Bits(lo, hi int) U3 {
	p := 3
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U3((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U3(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U3) SetBits[Int Integer](lo, hi int, v Int) {
	p := 3
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U3((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U3.cast((*u &^ mask) | ((U3(v) << U3(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U3) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 3 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U3) At(lo int, hi ...int) Range[U3] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 3 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 3 + last
		}
	}
	return Range[U3]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (u U3) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U3) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 3 + lo
	}
	mask := U3(uint64(0xff) << lo)
	*u = U3.cast((*u &^ mask) | ((U3(v) << uint(lo)) & mask))
}

// I3 is an 3-bit signed integer in two's complement.
type I3 int8

// AsI3 returns a I3 representing v reduced to 3 bits.
func AsI3[Int Integer](v Int) I3 { return I3.cast(I3(v)) }

func (I3) nbits() int          { return 3 }
func (I3) width() (w [3]uint8) { return }
func (i I3) cast() I3          { return i << 5 >> 5 }

// Set assigns v reduced to 3 bits to u.
func (i *I3) Set[Int Integer](v Int) I3 { *i = I3(v).cast(); return *i }

// Add returns i+o reduced to 3 bits.
func (i I3) Add[Int Integer](o Int) I3 { return I3.cast(i + I3(o)) }

// Sub returns i-o reduced to 3 bits.
func (i I3) Sub[Int Integer](o Int) I3 { return I3.cast(i - I3(o)) }

// Inc returns i+1 reduced to 3 bits.
func (i I3) Inc() I3 { return I3.cast(i + 1) }

// Dec returns i-1 reduced to 3 bits.
func (i I3) Dec() I3 { return I3.cast(i - 1) }

// Mul returns i*o reduced to 3 bits.
func (i I3) Mul[Int Integer](o Int) I3 { return I3.cast(i * I3(o)) }

// Div returns i divided by o.
func (i I3) Div(o I3) I3 { return I3.cast(i / o) }

// Mod returns i modulo o.
func (i I3) Mod(o I3) I3 { return I3.cast(i % o) }

// And returns i&o reduced to 3 bits.
func (i I3) And[Int Integer](o Int) I3 { return I3.cast(i & I3(o)) }

// Or returns i|o reduced to 3 bits.
func (i I3) Or[Int Integer](o Int) I3 { return I3.cast(i | I3(o)) }

// Xor returns i^o reduced to 3 bits.
func (i I3) Xor[Int Integer](o Int) I3 { return I3.cast(i ^ I3(o)) }

// Shr returns i>>o reduced to 3 bits.
func (i I3) Shr[Int Integer](o Int) I3 { return I3.cast(i >> o) }

// Shl returns i<<o reduced to 3 bits.
func (i I3) Shl[Int Integer](o Int) I3 { return I3.cast(i << o) }

// Not returns bitwise complement of i reduced to 3 bits.
func (i I3) Not() I3 { return I3.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I3) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I3) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U3 bit pattern.
func (i I3) Unsigned() U3 { return U3.cast(U3(i)) }

// Clamp returns value saturated into the representable range of I3.
func (i I3) Clamp[Int Integer](value Int) I3 {
	if value < 0 {
		return I3(max(int64(value), -4))
	}
	return I3(min(uint64(value), 0x3))
}

// Clip masks i to a bits-wide low field and sign-extends to 3 bits.
func (i I3) Clip(bits int) I3 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I3(uint64(i)&m^b) - I3(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I3) Bit(index int) I3 {
	if index < 0 {
		index = 3 + index
	}
	return (i >> I3(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I3) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 3 + index
	}
	bit := I3(1) << I3(index)
	*i = I3.cast((*i &^ bit) | ((I3(v) & 1) << I3(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I3) Bits(lo, hi int) I3 {
	p := 3
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I3((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I3(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I3) SetBits[Int Integer](lo, hi int, v Int) {
	p := 3
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I3((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I3.cast((*i &^ mask) | ((I3(v) << I3(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I3) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 3 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I3) At(lo int, hi ...int) Range[I3] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 3 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 3 + last
		}
	}
	return Range[I3]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (i I3) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I3) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 3 + lo
	}
	mask := I3(uint64(0xff) << lo)
	*i = I3.cast((*i &^ mask) | ((I3(v) << uint(lo)) & mask))
}

// U4 is an 4-bit unsigned integer.
type U4 uint8

// AsU4 returns a U4 representing v reduced to 4 bits.
func AsU4[Int Integer](v Int) U4 { return U4.cast(U4(v)) }

func (U4) nbits() int          { return 4 }
func (U4) width() (w [4]uint8) { return }
func (u U4) mask() U4          { return 0xf }
func (u U4) cast() U4          { return u & u.mask() }

// Set assigns v reduced to 4 bits to u.
func (u *U4) Set[Int Integer](v Int) U4 { *u = U4(v).cast(); return *u }

// Add returns u+o reduced to 4 bits.
func (u U4) Add[Int Integer](o Int) U4 { return U4.cast(u + U4(o)) }

// Sub returns u-o reduced to 4 bits.
func (u U4) Sub[Int Integer](o Int) U4 { return U4.cast(u - U4(o)) }

// Inc returns u+1 reduced to 4 bits.
func (u U4) Inc() U4 { return U4.cast(u + 1) }

// Dec returns u-1 reduced to 4 bits.
func (u U4) Dec() U4 { return U4.cast(u - 1) }

// Mul returns u*o reduced to 4 bits.
func (u U4) Mul[Int Integer](o Int) U4 { return U4.cast(u * U4(o)) }

// Div returns u divided by o.
func (u U4) Div(o U4) U4 { return U4.cast(u / o) }

// Mod returns u modulo o.
func (u U4) Mod(o U4) U4 { return U4.cast(u % o) }

// And returns u&o reduced to 4 bits.
func (u U4) And[Int Integer](o Int) U4 { return U4.cast(u & U4(o)) }

// Or returns u|o reduced to 4 bits.
func (u U4) Or[Int Integer](o Int) U4 { return U4.cast(u | U4(o)) }

// Xor returns u^o reduced to 4 bits.
func (u U4) Xor[Int Integer](o Int) U4 { return U4.cast(u ^ U4(o)) }

// Shr returns u>>o reduced to 4 bits.
func (u U4) Shr[Int Integer](o Int) U4 { return U4.cast(u >> o) }

// Shl returns u<<o reduced to 4 bits.
func (u U4) Shl[Int Integer](o Int) U4 { return U4.cast(u << o) }

// Not returns bitwise complement of u reduced to 4 bits.
func (u U4) Not() U4 { return U4.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U4) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U4) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U4 value.
func (u U4) Signed() I4 { return I4.cast(I4(u)) }

// Clamp returns value saturated into the representable range of U4.
func (u U4) Clamp[Int Integer](value Int) U4 {
	return U4(min(uint64(max(value, 0)), 0xf))
}

// Clip masks u to a bits-wide low field.
func (u U4) Clip(bits int) U4 {
	m := U4(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U4) Bit(index int) U4 {
	if index < 0 {
		index = 4 + index
	}
	return (u >> U4(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U4) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 4 + index
	}
	bit := U4(1) << U4(index)
	*u = U4.cast((*u &^ bit) | ((U4(v) & 1) << U4(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U4) Bits(lo, hi int) U4 {
	p := 4
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U4((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U4(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U4) SetBits[Int Integer](lo, hi int, v Int) {
	p := 4
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U4((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U4.cast((*u &^ mask) | ((U4(v) << U4(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U4) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 4 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U4) At(lo int, hi ...int) Range[U4] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 4 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 4 + last
		}
	}
	return Range[U4]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (u U4) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U4) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 4 + lo
	}
	mask := U4(uint64(0xff) << lo)
	*u = U4.cast((*u &^ mask) | ((U4(v) << uint(lo)) & mask))
}

// I4 is an 4-bit signed integer in two's complement.
type I4 int8

// AsI4 returns a I4 representing v reduced to 4 bits.
func AsI4[Int Integer](v Int) I4 { return I4.cast(I4(v)) }

func (I4) nbits() int          { return 4 }
func (I4) width() (w [4]uint8) { return }
func (i I4) cast() I4          { return i << 4 >> 4 }

// Set assigns v reduced to 4 bits to u.
func (i *I4) Set[Int Integer](v Int) I4 { *i = I4(v).cast(); return *i }

// Add returns i+o reduced to 4 bits.
func (i I4) Add[Int Integer](o Int) I4 { return I4.cast(i + I4(o)) }

// Sub returns i-o reduced to 4 bits.
func (i I4) Sub[Int Integer](o Int) I4 { return I4.cast(i - I4(o)) }

// Inc returns i+1 reduced to 4 bits.
func (i I4) Inc() I4 { return I4.cast(i + 1) }

// Dec returns i-1 reduced to 4 bits.
func (i I4) Dec() I4 { return I4.cast(i - 1) }

// Mul returns i*o reduced to 4 bits.
func (i I4) Mul[Int Integer](o Int) I4 { return I4.cast(i * I4(o)) }

// Div returns i divided by o.
func (i I4) Div(o I4) I4 { return I4.cast(i / o) }

// Mod returns i modulo o.
func (i I4) Mod(o I4) I4 { return I4.cast(i % o) }

// And returns i&o reduced to 4 bits.
func (i I4) And[Int Integer](o Int) I4 { return I4.cast(i & I4(o)) }

// Or returns i|o reduced to 4 bits.
func (i I4) Or[Int Integer](o Int) I4 { return I4.cast(i | I4(o)) }

// Xor returns i^o reduced to 4 bits.
func (i I4) Xor[Int Integer](o Int) I4 { return I4.cast(i ^ I4(o)) }

// Shr returns i>>o reduced to 4 bits.
func (i I4) Shr[Int Integer](o Int) I4 { return I4.cast(i >> o) }

// Shl returns i<<o reduced to 4 bits.
func (i I4) Shl[Int Integer](o Int) I4 { return I4.cast(i << o) }

// Not returns bitwise complement of i reduced to 4 bits.
func (i I4) Not() I4 { return I4.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I4) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I4) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U4 bit pattern.
func (i I4) Unsigned() U4 { return U4.cast(U4(i)) }

// Clamp returns value saturated into the representable range of I4.
func (i I4) Clamp[Int Integer](value Int) I4 {
	if value < 0 {
		return I4(max(int64(value), -8))
	}
	return I4(min(uint64(value), 0x7))
}

// Clip masks i to a bits-wide low field and sign-extends to 4 bits.
func (i I4) Clip(bits int) I4 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I4(uint64(i)&m^b) - I4(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I4) Bit(index int) I4 {
	if index < 0 {
		index = 4 + index
	}
	return (i >> I4(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I4) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 4 + index
	}
	bit := I4(1) << I4(index)
	*i = I4.cast((*i &^ bit) | ((I4(v) & 1) << I4(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I4) Bits(lo, hi int) I4 {
	p := 4
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I4((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I4(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I4) SetBits[Int Integer](lo, hi int, v Int) {
	p := 4
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I4((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I4.cast((*i &^ mask) | ((I4(v) << I4(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I4) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 4 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I4) At(lo int, hi ...int) Range[I4] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 4 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 4 + last
		}
	}
	return Range[I4]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (i I4) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I4) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 4 + lo
	}
	mask := I4(uint64(0xff) << lo)
	*i = I4.cast((*i &^ mask) | ((I4(v) << uint(lo)) & mask))
}

// U5 is an 5-bit unsigned integer.
type U5 uint8

// AsU5 returns a U5 representing v reduced to 5 bits.
func AsU5[Int Integer](v Int) U5 { return U5.cast(U5(v)) }

func (U5) nbits() int          { return 5 }
func (U5) width() (w [5]uint8) { return }
func (u U5) mask() U5          { return 0x1f }
func (u U5) cast() U5          { return u & u.mask() }

// Set assigns v reduced to 5 bits to u.
func (u *U5) Set[Int Integer](v Int) U5 { *u = U5(v).cast(); return *u }

// Add returns u+o reduced to 5 bits.
func (u U5) Add[Int Integer](o Int) U5 { return U5.cast(u + U5(o)) }

// Sub returns u-o reduced to 5 bits.
func (u U5) Sub[Int Integer](o Int) U5 { return U5.cast(u - U5(o)) }

// Inc returns u+1 reduced to 5 bits.
func (u U5) Inc() U5 { return U5.cast(u + 1) }

// Dec returns u-1 reduced to 5 bits.
func (u U5) Dec() U5 { return U5.cast(u - 1) }

// Mul returns u*o reduced to 5 bits.
func (u U5) Mul[Int Integer](o Int) U5 { return U5.cast(u * U5(o)) }

// Div returns u divided by o.
func (u U5) Div(o U5) U5 { return U5.cast(u / o) }

// Mod returns u modulo o.
func (u U5) Mod(o U5) U5 { return U5.cast(u % o) }

// And returns u&o reduced to 5 bits.
func (u U5) And[Int Integer](o Int) U5 { return U5.cast(u & U5(o)) }

// Or returns u|o reduced to 5 bits.
func (u U5) Or[Int Integer](o Int) U5 { return U5.cast(u | U5(o)) }

// Xor returns u^o reduced to 5 bits.
func (u U5) Xor[Int Integer](o Int) U5 { return U5.cast(u ^ U5(o)) }

// Shr returns u>>o reduced to 5 bits.
func (u U5) Shr[Int Integer](o Int) U5 { return U5.cast(u >> o) }

// Shl returns u<<o reduced to 5 bits.
func (u U5) Shl[Int Integer](o Int) U5 { return U5.cast(u << o) }

// Not returns bitwise complement of u reduced to 5 bits.
func (u U5) Not() U5 { return U5.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U5) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U5) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U5 value.
func (u U5) Signed() I5 { return I5.cast(I5(u)) }

// Clamp returns value saturated into the representable range of U5.
func (u U5) Clamp[Int Integer](value Int) U5 {
	return U5(min(uint64(max(value, 0)), 0x1f))
}

// Clip masks u to a bits-wide low field.
func (u U5) Clip(bits int) U5 {
	m := U5(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U5) Bit(index int) U5 {
	if index < 0 {
		index = 5 + index
	}
	return (u >> U5(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U5) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 5 + index
	}
	bit := U5(1) << U5(index)
	*u = U5.cast((*u &^ bit) | ((U5(v) & 1) << U5(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U5) Bits(lo, hi int) U5 {
	p := 5
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U5((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U5(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U5) SetBits[Int Integer](lo, hi int, v Int) {
	p := 5
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U5((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U5.cast((*u &^ mask) | ((U5(v) << U5(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U5) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 5 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U5) At(lo int, hi ...int) Range[U5] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 5 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 5 + last
		}
	}
	return Range[U5]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (u U5) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U5) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 5 + lo
	}
	mask := U5(uint64(0xff) << lo)
	*u = U5.cast((*u &^ mask) | ((U5(v) << uint(lo)) & mask))
}

// I5 is an 5-bit signed integer in two's complement.
type I5 int8

// AsI5 returns a I5 representing v reduced to 5 bits.
func AsI5[Int Integer](v Int) I5 { return I5.cast(I5(v)) }

func (I5) nbits() int          { return 5 }
func (I5) width() (w [5]uint8) { return }
func (i I5) cast() I5          { return i << 3 >> 3 }

// Set assigns v reduced to 5 bits to u.
func (i *I5) Set[Int Integer](v Int) I5 { *i = I5(v).cast(); return *i }

// Add returns i+o reduced to 5 bits.
func (i I5) Add[Int Integer](o Int) I5 { return I5.cast(i + I5(o)) }

// Sub returns i-o reduced to 5 bits.
func (i I5) Sub[Int Integer](o Int) I5 { return I5.cast(i - I5(o)) }

// Inc returns i+1 reduced to 5 bits.
func (i I5) Inc() I5 { return I5.cast(i + 1) }

// Dec returns i-1 reduced to 5 bits.
func (i I5) Dec() I5 { return I5.cast(i - 1) }

// Mul returns i*o reduced to 5 bits.
func (i I5) Mul[Int Integer](o Int) I5 { return I5.cast(i * I5(o)) }

// Div returns i divided by o.
func (i I5) Div(o I5) I5 { return I5.cast(i / o) }

// Mod returns i modulo o.
func (i I5) Mod(o I5) I5 { return I5.cast(i % o) }

// And returns i&o reduced to 5 bits.
func (i I5) And[Int Integer](o Int) I5 { return I5.cast(i & I5(o)) }

// Or returns i|o reduced to 5 bits.
func (i I5) Or[Int Integer](o Int) I5 { return I5.cast(i | I5(o)) }

// Xor returns i^o reduced to 5 bits.
func (i I5) Xor[Int Integer](o Int) I5 { return I5.cast(i ^ I5(o)) }

// Shr returns i>>o reduced to 5 bits.
func (i I5) Shr[Int Integer](o Int) I5 { return I5.cast(i >> o) }

// Shl returns i<<o reduced to 5 bits.
func (i I5) Shl[Int Integer](o Int) I5 { return I5.cast(i << o) }

// Not returns bitwise complement of i reduced to 5 bits.
func (i I5) Not() I5 { return I5.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I5) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I5) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U5 bit pattern.
func (i I5) Unsigned() U5 { return U5.cast(U5(i)) }

// Clamp returns value saturated into the representable range of I5.
func (i I5) Clamp[Int Integer](value Int) I5 {
	if value < 0 {
		return I5(max(int64(value), -16))
	}
	return I5(min(uint64(value), 0xf))
}

// Clip masks i to a bits-wide low field and sign-extends to 5 bits.
func (i I5) Clip(bits int) I5 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I5(uint64(i)&m^b) - I5(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I5) Bit(index int) I5 {
	if index < 0 {
		index = 5 + index
	}
	return (i >> I5(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I5) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 5 + index
	}
	bit := I5(1) << I5(index)
	*i = I5.cast((*i &^ bit) | ((I5(v) & 1) << I5(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I5) Bits(lo, hi int) I5 {
	p := 5
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I5((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I5(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I5) SetBits[Int Integer](lo, hi int, v Int) {
	p := 5
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I5((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I5.cast((*i &^ mask) | ((I5(v) << I5(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I5) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 5 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I5) At(lo int, hi ...int) Range[I5] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 5 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 5 + last
		}
	}
	return Range[I5]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (i I5) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I5) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 5 + lo
	}
	mask := I5(uint64(0xff) << lo)
	*i = I5.cast((*i &^ mask) | ((I5(v) << uint(lo)) & mask))
}

// U6 is an 6-bit unsigned integer.
type U6 uint8

// AsU6 returns a U6 representing v reduced to 6 bits.
func AsU6[Int Integer](v Int) U6 { return U6.cast(U6(v)) }

func (U6) nbits() int          { return 6 }
func (U6) width() (w [6]uint8) { return }
func (u U6) mask() U6          { return 0x3f }
func (u U6) cast() U6          { return u & u.mask() }

// Set assigns v reduced to 6 bits to u.
func (u *U6) Set[Int Integer](v Int) U6 { *u = U6(v).cast(); return *u }

// Add returns u+o reduced to 6 bits.
func (u U6) Add[Int Integer](o Int) U6 { return U6.cast(u + U6(o)) }

// Sub returns u-o reduced to 6 bits.
func (u U6) Sub[Int Integer](o Int) U6 { return U6.cast(u - U6(o)) }

// Inc returns u+1 reduced to 6 bits.
func (u U6) Inc() U6 { return U6.cast(u + 1) }

// Dec returns u-1 reduced to 6 bits.
func (u U6) Dec() U6 { return U6.cast(u - 1) }

// Mul returns u*o reduced to 6 bits.
func (u U6) Mul[Int Integer](o Int) U6 { return U6.cast(u * U6(o)) }

// Div returns u divided by o.
func (u U6) Div(o U6) U6 { return U6.cast(u / o) }

// Mod returns u modulo o.
func (u U6) Mod(o U6) U6 { return U6.cast(u % o) }

// And returns u&o reduced to 6 bits.
func (u U6) And[Int Integer](o Int) U6 { return U6.cast(u & U6(o)) }

// Or returns u|o reduced to 6 bits.
func (u U6) Or[Int Integer](o Int) U6 { return U6.cast(u | U6(o)) }

// Xor returns u^o reduced to 6 bits.
func (u U6) Xor[Int Integer](o Int) U6 { return U6.cast(u ^ U6(o)) }

// Shr returns u>>o reduced to 6 bits.
func (u U6) Shr[Int Integer](o Int) U6 { return U6.cast(u >> o) }

// Shl returns u<<o reduced to 6 bits.
func (u U6) Shl[Int Integer](o Int) U6 { return U6.cast(u << o) }

// Not returns bitwise complement of u reduced to 6 bits.
func (u U6) Not() U6 { return U6.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U6) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U6) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U6 value.
func (u U6) Signed() I6 { return I6.cast(I6(u)) }

// Clamp returns value saturated into the representable range of U6.
func (u U6) Clamp[Int Integer](value Int) U6 {
	return U6(min(uint64(max(value, 0)), 0x3f))
}

// Clip masks u to a bits-wide low field.
func (u U6) Clip(bits int) U6 {
	m := U6(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U6) Bit(index int) U6 {
	if index < 0 {
		index = 6 + index
	}
	return (u >> U6(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U6) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 6 + index
	}
	bit := U6(1) << U6(index)
	*u = U6.cast((*u &^ bit) | ((U6(v) & 1) << U6(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U6) Bits(lo, hi int) U6 {
	p := 6
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U6((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U6(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U6) SetBits[Int Integer](lo, hi int, v Int) {
	p := 6
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U6((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U6.cast((*u &^ mask) | ((U6(v) << U6(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U6) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 6 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U6) At(lo int, hi ...int) Range[U6] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 6 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 6 + last
		}
	}
	return Range[U6]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (u U6) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U6) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 6 + lo
	}
	mask := U6(uint64(0xff) << lo)
	*u = U6.cast((*u &^ mask) | ((U6(v) << uint(lo)) & mask))
}

// I6 is an 6-bit signed integer in two's complement.
type I6 int8

// AsI6 returns a I6 representing v reduced to 6 bits.
func AsI6[Int Integer](v Int) I6 { return I6.cast(I6(v)) }

func (I6) nbits() int          { return 6 }
func (I6) width() (w [6]uint8) { return }
func (i I6) cast() I6          { return i << 2 >> 2 }

// Set assigns v reduced to 6 bits to u.
func (i *I6) Set[Int Integer](v Int) I6 { *i = I6(v).cast(); return *i }

// Add returns i+o reduced to 6 bits.
func (i I6) Add[Int Integer](o Int) I6 { return I6.cast(i + I6(o)) }

// Sub returns i-o reduced to 6 bits.
func (i I6) Sub[Int Integer](o Int) I6 { return I6.cast(i - I6(o)) }

// Inc returns i+1 reduced to 6 bits.
func (i I6) Inc() I6 { return I6.cast(i + 1) }

// Dec returns i-1 reduced to 6 bits.
func (i I6) Dec() I6 { return I6.cast(i - 1) }

// Mul returns i*o reduced to 6 bits.
func (i I6) Mul[Int Integer](o Int) I6 { return I6.cast(i * I6(o)) }

// Div returns i divided by o.
func (i I6) Div(o I6) I6 { return I6.cast(i / o) }

// Mod returns i modulo o.
func (i I6) Mod(o I6) I6 { return I6.cast(i % o) }

// And returns i&o reduced to 6 bits.
func (i I6) And[Int Integer](o Int) I6 { return I6.cast(i & I6(o)) }

// Or returns i|o reduced to 6 bits.
func (i I6) Or[Int Integer](o Int) I6 { return I6.cast(i | I6(o)) }

// Xor returns i^o reduced to 6 bits.
func (i I6) Xor[Int Integer](o Int) I6 { return I6.cast(i ^ I6(o)) }

// Shr returns i>>o reduced to 6 bits.
func (i I6) Shr[Int Integer](o Int) I6 { return I6.cast(i >> o) }

// Shl returns i<<o reduced to 6 bits.
func (i I6) Shl[Int Integer](o Int) I6 { return I6.cast(i << o) }

// Not returns bitwise complement of i reduced to 6 bits.
func (i I6) Not() I6 { return I6.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I6) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I6) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U6 bit pattern.
func (i I6) Unsigned() U6 { return U6.cast(U6(i)) }

// Clamp returns value saturated into the representable range of I6.
func (i I6) Clamp[Int Integer](value Int) I6 {
	if value < 0 {
		return I6(max(int64(value), -32))
	}
	return I6(min(uint64(value), 0x1f))
}

// Clip masks i to a bits-wide low field and sign-extends to 6 bits.
func (i I6) Clip(bits int) I6 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I6(uint64(i)&m^b) - I6(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I6) Bit(index int) I6 {
	if index < 0 {
		index = 6 + index
	}
	return (i >> I6(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I6) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 6 + index
	}
	bit := I6(1) << I6(index)
	*i = I6.cast((*i &^ bit) | ((I6(v) & 1) << I6(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I6) Bits(lo, hi int) I6 {
	p := 6
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I6((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I6(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I6) SetBits[Int Integer](lo, hi int, v Int) {
	p := 6
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I6((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I6.cast((*i &^ mask) | ((I6(v) << I6(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I6) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 6 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I6) At(lo int, hi ...int) Range[I6] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 6 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 6 + last
		}
	}
	return Range[I6]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (i I6) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I6) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 6 + lo
	}
	mask := I6(uint64(0xff) << lo)
	*i = I6.cast((*i &^ mask) | ((I6(v) << uint(lo)) & mask))
}

// U7 is an 7-bit unsigned integer.
type U7 uint8

// AsU7 returns a U7 representing v reduced to 7 bits.
func AsU7[Int Integer](v Int) U7 { return U7.cast(U7(v)) }

func (U7) nbits() int          { return 7 }
func (U7) width() (w [7]uint8) { return }
func (u U7) mask() U7          { return 0x7f }
func (u U7) cast() U7          { return u & u.mask() }

// Set assigns v reduced to 7 bits to u.
func (u *U7) Set[Int Integer](v Int) U7 { *u = U7(v).cast(); return *u }

// Add returns u+o reduced to 7 bits.
func (u U7) Add[Int Integer](o Int) U7 { return U7.cast(u + U7(o)) }

// Sub returns u-o reduced to 7 bits.
func (u U7) Sub[Int Integer](o Int) U7 { return U7.cast(u - U7(o)) }

// Inc returns u+1 reduced to 7 bits.
func (u U7) Inc() U7 { return U7.cast(u + 1) }

// Dec returns u-1 reduced to 7 bits.
func (u U7) Dec() U7 { return U7.cast(u - 1) }

// Mul returns u*o reduced to 7 bits.
func (u U7) Mul[Int Integer](o Int) U7 { return U7.cast(u * U7(o)) }

// Div returns u divided by o.
func (u U7) Div(o U7) U7 { return U7.cast(u / o) }

// Mod returns u modulo o.
func (u U7) Mod(o U7) U7 { return U7.cast(u % o) }

// And returns u&o reduced to 7 bits.
func (u U7) And[Int Integer](o Int) U7 { return U7.cast(u & U7(o)) }

// Or returns u|o reduced to 7 bits.
func (u U7) Or[Int Integer](o Int) U7 { return U7.cast(u | U7(o)) }

// Xor returns u^o reduced to 7 bits.
func (u U7) Xor[Int Integer](o Int) U7 { return U7.cast(u ^ U7(o)) }

// Shr returns u>>o reduced to 7 bits.
func (u U7) Shr[Int Integer](o Int) U7 { return U7.cast(u >> o) }

// Shl returns u<<o reduced to 7 bits.
func (u U7) Shl[Int Integer](o Int) U7 { return U7.cast(u << o) }

// Not returns bitwise complement of u reduced to 7 bits.
func (u U7) Not() U7 { return U7.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U7) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U7) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U7 value.
func (u U7) Signed() I7 { return I7.cast(I7(u)) }

// Clamp returns value saturated into the representable range of U7.
func (u U7) Clamp[Int Integer](value Int) U7 {
	return U7(min(uint64(max(value, 0)), 0x7f))
}

// Clip masks u to a bits-wide low field.
func (u U7) Clip(bits int) U7 {
	m := U7(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U7) Bit(index int) U7 {
	if index < 0 {
		index = 7 + index
	}
	return (u >> U7(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U7) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 7 + index
	}
	bit := U7(1) << U7(index)
	*u = U7.cast((*u &^ bit) | ((U7(v) & 1) << U7(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U7) Bits(lo, hi int) U7 {
	p := 7
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U7((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U7(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U7) SetBits[Int Integer](lo, hi int, v Int) {
	p := 7
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U7((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U7.cast((*u &^ mask) | ((U7(v) << U7(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U7) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 7 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U7) At(lo int, hi ...int) Range[U7] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 7 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 7 + last
		}
	}
	return Range[U7]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (u U7) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U7) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 7 + lo
	}
	mask := U7(uint64(0xff) << lo)
	*u = U7.cast((*u &^ mask) | ((U7(v) << uint(lo)) & mask))
}

// I7 is an 7-bit signed integer in two's complement.
type I7 int8

// AsI7 returns a I7 representing v reduced to 7 bits.
func AsI7[Int Integer](v Int) I7 { return I7.cast(I7(v)) }

func (I7) nbits() int          { return 7 }
func (I7) width() (w [7]uint8) { return }
func (i I7) cast() I7          { return i << 1 >> 1 }

// Set assigns v reduced to 7 bits to u.
func (i *I7) Set[Int Integer](v Int) I7 { *i = I7(v).cast(); return *i }

// Add returns i+o reduced to 7 bits.
func (i I7) Add[Int Integer](o Int) I7 { return I7.cast(i + I7(o)) }

// Sub returns i-o reduced to 7 bits.
func (i I7) Sub[Int Integer](o Int) I7 { return I7.cast(i - I7(o)) }

// Inc returns i+1 reduced to 7 bits.
func (i I7) Inc() I7 { return I7.cast(i + 1) }

// Dec returns i-1 reduced to 7 bits.
func (i I7) Dec() I7 { return I7.cast(i - 1) }

// Mul returns i*o reduced to 7 bits.
func (i I7) Mul[Int Integer](o Int) I7 { return I7.cast(i * I7(o)) }

// Div returns i divided by o.
func (i I7) Div(o I7) I7 { return I7.cast(i / o) }

// Mod returns i modulo o.
func (i I7) Mod(o I7) I7 { return I7.cast(i % o) }

// And returns i&o reduced to 7 bits.
func (i I7) And[Int Integer](o Int) I7 { return I7.cast(i & I7(o)) }

// Or returns i|o reduced to 7 bits.
func (i I7) Or[Int Integer](o Int) I7 { return I7.cast(i | I7(o)) }

// Xor returns i^o reduced to 7 bits.
func (i I7) Xor[Int Integer](o Int) I7 { return I7.cast(i ^ I7(o)) }

// Shr returns i>>o reduced to 7 bits.
func (i I7) Shr[Int Integer](o Int) I7 { return I7.cast(i >> o) }

// Shl returns i<<o reduced to 7 bits.
func (i I7) Shl[Int Integer](o Int) I7 { return I7.cast(i << o) }

// Not returns bitwise complement of i reduced to 7 bits.
func (i I7) Not() I7 { return I7.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I7) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I7) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U7 bit pattern.
func (i I7) Unsigned() U7 { return U7.cast(U7(i)) }

// Clamp returns value saturated into the representable range of I7.
func (i I7) Clamp[Int Integer](value Int) I7 {
	if value < 0 {
		return I7(max(int64(value), -64))
	}
	return I7(min(uint64(value), 0x3f))
}

// Clip masks i to a bits-wide low field and sign-extends to 7 bits.
func (i I7) Clip(bits int) I7 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I7(uint64(i)&m^b) - I7(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I7) Bit(index int) I7 {
	if index < 0 {
		index = 7 + index
	}
	return (i >> I7(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I7) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 7 + index
	}
	bit := I7(1) << I7(index)
	*i = I7.cast((*i &^ bit) | ((I7(v) & 1) << I7(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I7) Bits(lo, hi int) I7 {
	p := 7
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I7((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I7(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I7) SetBits[Int Integer](lo, hi int, v Int) {
	p := 7
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I7((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I7.cast((*i &^ mask) | ((I7(v) << I7(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I7) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 7 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I7) At(lo int, hi ...int) Range[I7] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 7 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 7 + last
		}
	}
	return Range[I7]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (i I7) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I7) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 7 + lo
	}
	mask := I7(uint64(0xff) << lo)
	*i = I7.cast((*i &^ mask) | ((I7(v) << uint(lo)) & mask))
}

// U8 is an 8-bit unsigned integer.
type U8 uint8

// AsU8 returns a U8 representing v reduced to 8 bits.
func AsU8[Int Integer](v Int) U8 { return U8.cast(U8(v)) }

func (U8) nbits() int          { return 8 }
func (U8) width() (w [8]uint8) { return }
func (u U8) mask() U8          { return 0xff }
func (u U8) cast() U8          { return u & u.mask() }

// Set assigns v reduced to 8 bits to u.
func (u *U8) Set[Int Integer](v Int) U8 { *u = U8(v).cast(); return *u }

// Add returns u+o reduced to 8 bits.
func (u U8) Add[Int Integer](o Int) U8 { return U8.cast(u + U8(o)) }

// Sub returns u-o reduced to 8 bits.
func (u U8) Sub[Int Integer](o Int) U8 { return U8.cast(u - U8(o)) }

// Inc returns u+1 reduced to 8 bits.
func (u U8) Inc() U8 { return U8.cast(u + 1) }

// Dec returns u-1 reduced to 8 bits.
func (u U8) Dec() U8 { return U8.cast(u - 1) }

// Mul returns u*o reduced to 8 bits.
func (u U8) Mul[Int Integer](o Int) U8 { return U8.cast(u * U8(o)) }

// Div returns u divided by o.
func (u U8) Div(o U8) U8 { return U8.cast(u / o) }

// Mod returns u modulo o.
func (u U8) Mod(o U8) U8 { return U8.cast(u % o) }

// And returns u&o reduced to 8 bits.
func (u U8) And[Int Integer](o Int) U8 { return U8.cast(u & U8(o)) }

// Or returns u|o reduced to 8 bits.
func (u U8) Or[Int Integer](o Int) U8 { return U8.cast(u | U8(o)) }

// Xor returns u^o reduced to 8 bits.
func (u U8) Xor[Int Integer](o Int) U8 { return U8.cast(u ^ U8(o)) }

// Shr returns u>>o reduced to 8 bits.
func (u U8) Shr[Int Integer](o Int) U8 { return U8.cast(u >> o) }

// Shl returns u<<o reduced to 8 bits.
func (u U8) Shl[Int Integer](o Int) U8 { return U8.cast(u << o) }

// Not returns bitwise complement of u reduced to 8 bits.
func (u U8) Not() U8 { return U8.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U8) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U8) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U8 value.
func (u U8) Signed() I8 { return I8.cast(I8(u)) }

// Clamp returns value saturated into the representable range of U8.
func (u U8) Clamp[Int Integer](value Int) U8 {
	return U8(min(uint64(max(value, 0)), 0xff))
}

// Clip masks u to a bits-wide low field.
func (u U8) Clip(bits int) U8 {
	m := U8(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U8) Bit(index int) U8 {
	if index < 0 {
		index = 8 + index
	}
	return (u >> U8(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U8) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 8 + index
	}
	bit := U8(1) << U8(index)
	*u = U8.cast((*u &^ bit) | ((U8(v) & 1) << U8(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U8) Bits(lo, hi int) U8 {
	p := 8
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U8((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U8(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U8) SetBits[Int Integer](lo, hi int, v Int) {
	p := 8
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U8((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U8.cast((*u &^ mask) | ((U8(v) << U8(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U8) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 8 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U8) At(lo int, hi ...int) Range[U8] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 8 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 8 + last
		}
	}
	return Range[U8]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (u U8) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U8) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 8 + lo
	}
	mask := U8(uint64(0xff) << lo)
	*u = U8.cast((*u &^ mask) | ((U8(v) << uint(lo)) & mask))
}

// I8 is an 8-bit signed integer in two's complement.
type I8 int8

// AsI8 returns a I8 representing v reduced to 8 bits.
func AsI8[Int Integer](v Int) I8 { return I8.cast(I8(v)) }

func (I8) nbits() int          { return 8 }
func (I8) width() (w [8]uint8) { return }
func (i I8) cast() I8          { return i }

// Set assigns v reduced to 8 bits to u.
func (i *I8) Set[Int Integer](v Int) I8 { *i = I8(v).cast(); return *i }

// Add returns i+o reduced to 8 bits.
func (i I8) Add[Int Integer](o Int) I8 { return I8.cast(i + I8(o)) }

// Sub returns i-o reduced to 8 bits.
func (i I8) Sub[Int Integer](o Int) I8 { return I8.cast(i - I8(o)) }

// Inc returns i+1 reduced to 8 bits.
func (i I8) Inc() I8 { return I8.cast(i + 1) }

// Dec returns i-1 reduced to 8 bits.
func (i I8) Dec() I8 { return I8.cast(i - 1) }

// Mul returns i*o reduced to 8 bits.
func (i I8) Mul[Int Integer](o Int) I8 { return I8.cast(i * I8(o)) }

// Div returns i divided by o.
func (i I8) Div(o I8) I8 { return I8.cast(i / o) }

// Mod returns i modulo o.
func (i I8) Mod(o I8) I8 { return I8.cast(i % o) }

// And returns i&o reduced to 8 bits.
func (i I8) And[Int Integer](o Int) I8 { return I8.cast(i & I8(o)) }

// Or returns i|o reduced to 8 bits.
func (i I8) Or[Int Integer](o Int) I8 { return I8.cast(i | I8(o)) }

// Xor returns i^o reduced to 8 bits.
func (i I8) Xor[Int Integer](o Int) I8 { return I8.cast(i ^ I8(o)) }

// Shr returns i>>o reduced to 8 bits.
func (i I8) Shr[Int Integer](o Int) I8 { return I8.cast(i >> o) }

// Shl returns i<<o reduced to 8 bits.
func (i I8) Shl[Int Integer](o Int) I8 { return I8.cast(i << o) }

// Not returns bitwise complement of i reduced to 8 bits.
func (i I8) Not() I8 { return I8.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I8) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I8) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U8 bit pattern.
func (i I8) Unsigned() U8 { return U8.cast(U8(i)) }

// Clamp returns value saturated into the representable range of I8.
func (i I8) Clamp[Int Integer](value Int) I8 {
	if value < 0 {
		return I8(max(int64(value), -128))
	}
	return I8(min(uint64(value), 0x7f))
}

// Clip masks i to a bits-wide low field and sign-extends to 8 bits.
func (i I8) Clip(bits int) I8 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I8(uint64(i)&m^b) - I8(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I8) Bit(index int) I8 {
	if index < 0 {
		index = 8 + index
	}
	return (i >> I8(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I8) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 8 + index
	}
	bit := I8(1) << I8(index)
	*i = I8.cast((*i &^ bit) | ((I8(v) & 1) << I8(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I8) Bits(lo, hi int) I8 {
	p := 8
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I8((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I8(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I8) SetBits[Int Integer](lo, hi int, v Int) {
	p := 8
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I8((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I8.cast((*i &^ mask) | ((I8(v) << I8(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I8) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 8 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I8) At(lo int, hi ...int) Range[I8] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 8 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 8 + last
		}
	}
	return Range[I8]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (i I8) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I8) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 8 + lo
	}
	mask := I8(uint64(0xff) << lo)
	*i = I8.cast((*i &^ mask) | ((I8(v) << uint(lo)) & mask))
}

// U9 is an 9-bit unsigned integer.
type U9 uint16

// AsU9 returns a U9 representing v reduced to 9 bits.
func AsU9[Int Integer](v Int) U9 { return U9.cast(U9(v)) }

func (U9) nbits() int          { return 9 }
func (U9) width() (w [9]uint8) { return }
func (u U9) mask() U9          { return 0x1ff }
func (u U9) cast() U9          { return u & u.mask() }

// Set assigns v reduced to 9 bits to u.
func (u *U9) Set[Int Integer](v Int) U9 { *u = U9(v).cast(); return *u }

// Add returns u+o reduced to 9 bits.
func (u U9) Add[Int Integer](o Int) U9 { return U9.cast(u + U9(o)) }

// Sub returns u-o reduced to 9 bits.
func (u U9) Sub[Int Integer](o Int) U9 { return U9.cast(u - U9(o)) }

// Inc returns u+1 reduced to 9 bits.
func (u U9) Inc() U9 { return U9.cast(u + 1) }

// Dec returns u-1 reduced to 9 bits.
func (u U9) Dec() U9 { return U9.cast(u - 1) }

// Mul returns u*o reduced to 9 bits.
func (u U9) Mul[Int Integer](o Int) U9 { return U9.cast(u * U9(o)) }

// Div returns u divided by o.
func (u U9) Div(o U9) U9 { return U9.cast(u / o) }

// Mod returns u modulo o.
func (u U9) Mod(o U9) U9 { return U9.cast(u % o) }

// And returns u&o reduced to 9 bits.
func (u U9) And[Int Integer](o Int) U9 { return U9.cast(u & U9(o)) }

// Or returns u|o reduced to 9 bits.
func (u U9) Or[Int Integer](o Int) U9 { return U9.cast(u | U9(o)) }

// Xor returns u^o reduced to 9 bits.
func (u U9) Xor[Int Integer](o Int) U9 { return U9.cast(u ^ U9(o)) }

// Shr returns u>>o reduced to 9 bits.
func (u U9) Shr[Int Integer](o Int) U9 { return U9.cast(u >> o) }

// Shl returns u<<o reduced to 9 bits.
func (u U9) Shl[Int Integer](o Int) U9 { return U9.cast(u << o) }

// Not returns bitwise complement of u reduced to 9 bits.
func (u U9) Not() U9 { return U9.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U9) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U9) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U9 value.
func (u U9) Signed() I9 { return I9.cast(I9(u)) }

// Clamp returns value saturated into the representable range of U9.
func (u U9) Clamp[Int Integer](value Int) U9 {
	return U9(min(uint64(max(value, 0)), 0x1ff))
}

// Clip masks u to a bits-wide low field.
func (u U9) Clip(bits int) U9 {
	m := U9(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U9) Bit(index int) U9 {
	if index < 0 {
		index = 9 + index
	}
	return (u >> U9(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U9) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 9 + index
	}
	bit := U9(1) << U9(index)
	*u = U9.cast((*u &^ bit) | ((U9(v) & 1) << U9(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U9) Bits(lo, hi int) U9 {
	p := 9
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U9((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U9(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U9) SetBits[Int Integer](lo, hi int, v Int) {
	p := 9
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U9((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U9.cast((*u &^ mask) | ((U9(v) << U9(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U9) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 9 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U9) At(lo int, hi ...int) Range[U9] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 9 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 9 + last
		}
	}
	return Range[U9]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (u U9) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U9) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 9 + lo
	}
	mask := U9(uint64(0xff) << lo)
	*u = U9.cast((*u &^ mask) | ((U9(v) << uint(lo)) & mask))
}

// I9 is an 9-bit signed integer in two's complement.
type I9 int16

// AsI9 returns a I9 representing v reduced to 9 bits.
func AsI9[Int Integer](v Int) I9 { return I9.cast(I9(v)) }

func (I9) nbits() int          { return 9 }
func (I9) width() (w [9]uint8) { return }
func (i I9) cast() I9          { return i << 7 >> 7 }

// Set assigns v reduced to 9 bits to u.
func (i *I9) Set[Int Integer](v Int) I9 { *i = I9(v).cast(); return *i }

// Add returns i+o reduced to 9 bits.
func (i I9) Add[Int Integer](o Int) I9 { return I9.cast(i + I9(o)) }

// Sub returns i-o reduced to 9 bits.
func (i I9) Sub[Int Integer](o Int) I9 { return I9.cast(i - I9(o)) }

// Inc returns i+1 reduced to 9 bits.
func (i I9) Inc() I9 { return I9.cast(i + 1) }

// Dec returns i-1 reduced to 9 bits.
func (i I9) Dec() I9 { return I9.cast(i - 1) }

// Mul returns i*o reduced to 9 bits.
func (i I9) Mul[Int Integer](o Int) I9 { return I9.cast(i * I9(o)) }

// Div returns i divided by o.
func (i I9) Div(o I9) I9 { return I9.cast(i / o) }

// Mod returns i modulo o.
func (i I9) Mod(o I9) I9 { return I9.cast(i % o) }

// And returns i&o reduced to 9 bits.
func (i I9) And[Int Integer](o Int) I9 { return I9.cast(i & I9(o)) }

// Or returns i|o reduced to 9 bits.
func (i I9) Or[Int Integer](o Int) I9 { return I9.cast(i | I9(o)) }

// Xor returns i^o reduced to 9 bits.
func (i I9) Xor[Int Integer](o Int) I9 { return I9.cast(i ^ I9(o)) }

// Shr returns i>>o reduced to 9 bits.
func (i I9) Shr[Int Integer](o Int) I9 { return I9.cast(i >> o) }

// Shl returns i<<o reduced to 9 bits.
func (i I9) Shl[Int Integer](o Int) I9 { return I9.cast(i << o) }

// Not returns bitwise complement of i reduced to 9 bits.
func (i I9) Not() I9 { return I9.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I9) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I9) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U9 bit pattern.
func (i I9) Unsigned() U9 { return U9.cast(U9(i)) }

// Clamp returns value saturated into the representable range of I9.
func (i I9) Clamp[Int Integer](value Int) I9 {
	if value < 0 {
		return I9(max(int64(value), -256))
	}
	return I9(min(uint64(value), 0xff))
}

// Clip masks i to a bits-wide low field and sign-extends to 9 bits.
func (i I9) Clip(bits int) I9 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I9(uint64(i)&m^b) - I9(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I9) Bit(index int) I9 {
	if index < 0 {
		index = 9 + index
	}
	return (i >> I9(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I9) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 9 + index
	}
	bit := I9(1) << I9(index)
	*i = I9.cast((*i &^ bit) | ((I9(v) & 1) << I9(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I9) Bits(lo, hi int) I9 {
	p := 9
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I9((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I9(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I9) SetBits[Int Integer](lo, hi int, v Int) {
	p := 9
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I9((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I9.cast((*i &^ mask) | ((I9(v) << I9(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I9) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 9 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I9) At(lo int, hi ...int) Range[I9] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 9 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 9 + last
		}
	}
	return Range[I9]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (i I9) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I9) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 9 + lo
	}
	mask := I9(uint64(0xff) << lo)
	*i = I9.cast((*i &^ mask) | ((I9(v) << uint(lo)) & mask))
}

// U10 is an 10-bit unsigned integer.
type U10 uint16

// AsU10 returns a U10 representing v reduced to 10 bits.
func AsU10[Int Integer](v Int) U10 { return U10.cast(U10(v)) }

func (U10) nbits() int           { return 10 }
func (U10) width() (w [10]uint8) { return }
func (u U10) mask() U10          { return 0x3ff }
func (u U10) cast() U10          { return u & u.mask() }

// Set assigns v reduced to 10 bits to u.
func (u *U10) Set[Int Integer](v Int) U10 { *u = U10(v).cast(); return *u }

// Add returns u+o reduced to 10 bits.
func (u U10) Add[Int Integer](o Int) U10 { return U10.cast(u + U10(o)) }

// Sub returns u-o reduced to 10 bits.
func (u U10) Sub[Int Integer](o Int) U10 { return U10.cast(u - U10(o)) }

// Inc returns u+1 reduced to 10 bits.
func (u U10) Inc() U10 { return U10.cast(u + 1) }

// Dec returns u-1 reduced to 10 bits.
func (u U10) Dec() U10 { return U10.cast(u - 1) }

// Mul returns u*o reduced to 10 bits.
func (u U10) Mul[Int Integer](o Int) U10 { return U10.cast(u * U10(o)) }

// Div returns u divided by o.
func (u U10) Div(o U10) U10 { return U10.cast(u / o) }

// Mod returns u modulo o.
func (u U10) Mod(o U10) U10 { return U10.cast(u % o) }

// And returns u&o reduced to 10 bits.
func (u U10) And[Int Integer](o Int) U10 { return U10.cast(u & U10(o)) }

// Or returns u|o reduced to 10 bits.
func (u U10) Or[Int Integer](o Int) U10 { return U10.cast(u | U10(o)) }

// Xor returns u^o reduced to 10 bits.
func (u U10) Xor[Int Integer](o Int) U10 { return U10.cast(u ^ U10(o)) }

// Shr returns u>>o reduced to 10 bits.
func (u U10) Shr[Int Integer](o Int) U10 { return U10.cast(u >> o) }

// Shl returns u<<o reduced to 10 bits.
func (u U10) Shl[Int Integer](o Int) U10 { return U10.cast(u << o) }

// Not returns bitwise complement of u reduced to 10 bits.
func (u U10) Not() U10 { return U10.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U10) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U10) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U10 value.
func (u U10) Signed() I10 { return I10.cast(I10(u)) }

// Clamp returns value saturated into the representable range of U10.
func (u U10) Clamp[Int Integer](value Int) U10 {
	return U10(min(uint64(max(value, 0)), 0x3ff))
}

// Clip masks u to a bits-wide low field.
func (u U10) Clip(bits int) U10 {
	m := U10(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U10) Bit(index int) U10 {
	if index < 0 {
		index = 10 + index
	}
	return (u >> U10(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U10) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 10 + index
	}
	bit := U10(1) << U10(index)
	*u = U10.cast((*u &^ bit) | ((U10(v) & 1) << U10(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U10) Bits(lo, hi int) U10 {
	p := 10
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U10((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U10(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U10) SetBits[Int Integer](lo, hi int, v Int) {
	p := 10
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U10((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U10.cast((*u &^ mask) | ((U10(v) << U10(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U10) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 10 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U10) At(lo int, hi ...int) Range[U10] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 10 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 10 + last
		}
	}
	return Range[U10]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (u U10) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U10) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 10 + lo
	}
	mask := U10(uint64(0xff) << lo)
	*u = U10.cast((*u &^ mask) | ((U10(v) << uint(lo)) & mask))
}

// I10 is an 10-bit signed integer in two's complement.
type I10 int16

// AsI10 returns a I10 representing v reduced to 10 bits.
func AsI10[Int Integer](v Int) I10 { return I10.cast(I10(v)) }

func (I10) nbits() int           { return 10 }
func (I10) width() (w [10]uint8) { return }
func (i I10) cast() I10          { return i << 6 >> 6 }

// Set assigns v reduced to 10 bits to u.
func (i *I10) Set[Int Integer](v Int) I10 { *i = I10(v).cast(); return *i }

// Add returns i+o reduced to 10 bits.
func (i I10) Add[Int Integer](o Int) I10 { return I10.cast(i + I10(o)) }

// Sub returns i-o reduced to 10 bits.
func (i I10) Sub[Int Integer](o Int) I10 { return I10.cast(i - I10(o)) }

// Inc returns i+1 reduced to 10 bits.
func (i I10) Inc() I10 { return I10.cast(i + 1) }

// Dec returns i-1 reduced to 10 bits.
func (i I10) Dec() I10 { return I10.cast(i - 1) }

// Mul returns i*o reduced to 10 bits.
func (i I10) Mul[Int Integer](o Int) I10 { return I10.cast(i * I10(o)) }

// Div returns i divided by o.
func (i I10) Div(o I10) I10 { return I10.cast(i / o) }

// Mod returns i modulo o.
func (i I10) Mod(o I10) I10 { return I10.cast(i % o) }

// And returns i&o reduced to 10 bits.
func (i I10) And[Int Integer](o Int) I10 { return I10.cast(i & I10(o)) }

// Or returns i|o reduced to 10 bits.
func (i I10) Or[Int Integer](o Int) I10 { return I10.cast(i | I10(o)) }

// Xor returns i^o reduced to 10 bits.
func (i I10) Xor[Int Integer](o Int) I10 { return I10.cast(i ^ I10(o)) }

// Shr returns i>>o reduced to 10 bits.
func (i I10) Shr[Int Integer](o Int) I10 { return I10.cast(i >> o) }

// Shl returns i<<o reduced to 10 bits.
func (i I10) Shl[Int Integer](o Int) I10 { return I10.cast(i << o) }

// Not returns bitwise complement of i reduced to 10 bits.
func (i I10) Not() I10 { return I10.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I10) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I10) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U10 bit pattern.
func (i I10) Unsigned() U10 { return U10.cast(U10(i)) }

// Clamp returns value saturated into the representable range of I10.
func (i I10) Clamp[Int Integer](value Int) I10 {
	if value < 0 {
		return I10(max(int64(value), -512))
	}
	return I10(min(uint64(value), 0x1ff))
}

// Clip masks i to a bits-wide low field and sign-extends to 10 bits.
func (i I10) Clip(bits int) I10 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I10(uint64(i)&m^b) - I10(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I10) Bit(index int) I10 {
	if index < 0 {
		index = 10 + index
	}
	return (i >> I10(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I10) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 10 + index
	}
	bit := I10(1) << I10(index)
	*i = I10.cast((*i &^ bit) | ((I10(v) & 1) << I10(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I10) Bits(lo, hi int) I10 {
	p := 10
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I10((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I10(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I10) SetBits[Int Integer](lo, hi int, v Int) {
	p := 10
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I10((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I10.cast((*i &^ mask) | ((I10(v) << I10(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I10) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 10 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I10) At(lo int, hi ...int) Range[I10] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 10 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 10 + last
		}
	}
	return Range[I10]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (i I10) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I10) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 10 + lo
	}
	mask := I10(uint64(0xff) << lo)
	*i = I10.cast((*i &^ mask) | ((I10(v) << uint(lo)) & mask))
}

// U11 is an 11-bit unsigned integer.
type U11 uint16

// AsU11 returns a U11 representing v reduced to 11 bits.
func AsU11[Int Integer](v Int) U11 { return U11.cast(U11(v)) }

func (U11) nbits() int           { return 11 }
func (U11) width() (w [11]uint8) { return }
func (u U11) mask() U11          { return 0x7ff }
func (u U11) cast() U11          { return u & u.mask() }

// Set assigns v reduced to 11 bits to u.
func (u *U11) Set[Int Integer](v Int) U11 { *u = U11(v).cast(); return *u }

// Add returns u+o reduced to 11 bits.
func (u U11) Add[Int Integer](o Int) U11 { return U11.cast(u + U11(o)) }

// Sub returns u-o reduced to 11 bits.
func (u U11) Sub[Int Integer](o Int) U11 { return U11.cast(u - U11(o)) }

// Inc returns u+1 reduced to 11 bits.
func (u U11) Inc() U11 { return U11.cast(u + 1) }

// Dec returns u-1 reduced to 11 bits.
func (u U11) Dec() U11 { return U11.cast(u - 1) }

// Mul returns u*o reduced to 11 bits.
func (u U11) Mul[Int Integer](o Int) U11 { return U11.cast(u * U11(o)) }

// Div returns u divided by o.
func (u U11) Div(o U11) U11 { return U11.cast(u / o) }

// Mod returns u modulo o.
func (u U11) Mod(o U11) U11 { return U11.cast(u % o) }

// And returns u&o reduced to 11 bits.
func (u U11) And[Int Integer](o Int) U11 { return U11.cast(u & U11(o)) }

// Or returns u|o reduced to 11 bits.
func (u U11) Or[Int Integer](o Int) U11 { return U11.cast(u | U11(o)) }

// Xor returns u^o reduced to 11 bits.
func (u U11) Xor[Int Integer](o Int) U11 { return U11.cast(u ^ U11(o)) }

// Shr returns u>>o reduced to 11 bits.
func (u U11) Shr[Int Integer](o Int) U11 { return U11.cast(u >> o) }

// Shl returns u<<o reduced to 11 bits.
func (u U11) Shl[Int Integer](o Int) U11 { return U11.cast(u << o) }

// Not returns bitwise complement of u reduced to 11 bits.
func (u U11) Not() U11 { return U11.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U11) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U11) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U11 value.
func (u U11) Signed() I11 { return I11.cast(I11(u)) }

// Clamp returns value saturated into the representable range of U11.
func (u U11) Clamp[Int Integer](value Int) U11 {
	return U11(min(uint64(max(value, 0)), 0x7ff))
}

// Clip masks u to a bits-wide low field.
func (u U11) Clip(bits int) U11 {
	m := U11(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U11) Bit(index int) U11 {
	if index < 0 {
		index = 11 + index
	}
	return (u >> U11(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U11) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 11 + index
	}
	bit := U11(1) << U11(index)
	*u = U11.cast((*u &^ bit) | ((U11(v) & 1) << U11(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U11) Bits(lo, hi int) U11 {
	p := 11
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U11((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U11(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U11) SetBits[Int Integer](lo, hi int, v Int) {
	p := 11
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U11((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U11.cast((*u &^ mask) | ((U11(v) << U11(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U11) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 11 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U11) At(lo int, hi ...int) Range[U11] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 11 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 11 + last
		}
	}
	return Range[U11]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (u U11) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U11) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 11 + lo
	}
	mask := U11(uint64(0xff) << lo)
	*u = U11.cast((*u &^ mask) | ((U11(v) << uint(lo)) & mask))
}

// I11 is an 11-bit signed integer in two's complement.
type I11 int16

// AsI11 returns a I11 representing v reduced to 11 bits.
func AsI11[Int Integer](v Int) I11 { return I11.cast(I11(v)) }

func (I11) nbits() int           { return 11 }
func (I11) width() (w [11]uint8) { return }
func (i I11) cast() I11          { return i << 5 >> 5 }

// Set assigns v reduced to 11 bits to u.
func (i *I11) Set[Int Integer](v Int) I11 { *i = I11(v).cast(); return *i }

// Add returns i+o reduced to 11 bits.
func (i I11) Add[Int Integer](o Int) I11 { return I11.cast(i + I11(o)) }

// Sub returns i-o reduced to 11 bits.
func (i I11) Sub[Int Integer](o Int) I11 { return I11.cast(i - I11(o)) }

// Inc returns i+1 reduced to 11 bits.
func (i I11) Inc() I11 { return I11.cast(i + 1) }

// Dec returns i-1 reduced to 11 bits.
func (i I11) Dec() I11 { return I11.cast(i - 1) }

// Mul returns i*o reduced to 11 bits.
func (i I11) Mul[Int Integer](o Int) I11 { return I11.cast(i * I11(o)) }

// Div returns i divided by o.
func (i I11) Div(o I11) I11 { return I11.cast(i / o) }

// Mod returns i modulo o.
func (i I11) Mod(o I11) I11 { return I11.cast(i % o) }

// And returns i&o reduced to 11 bits.
func (i I11) And[Int Integer](o Int) I11 { return I11.cast(i & I11(o)) }

// Or returns i|o reduced to 11 bits.
func (i I11) Or[Int Integer](o Int) I11 { return I11.cast(i | I11(o)) }

// Xor returns i^o reduced to 11 bits.
func (i I11) Xor[Int Integer](o Int) I11 { return I11.cast(i ^ I11(o)) }

// Shr returns i>>o reduced to 11 bits.
func (i I11) Shr[Int Integer](o Int) I11 { return I11.cast(i >> o) }

// Shl returns i<<o reduced to 11 bits.
func (i I11) Shl[Int Integer](o Int) I11 { return I11.cast(i << o) }

// Not returns bitwise complement of i reduced to 11 bits.
func (i I11) Not() I11 { return I11.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I11) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I11) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U11 bit pattern.
func (i I11) Unsigned() U11 { return U11.cast(U11(i)) }

// Clamp returns value saturated into the representable range of I11.
func (i I11) Clamp[Int Integer](value Int) I11 {
	if value < 0 {
		return I11(max(int64(value), -1024))
	}
	return I11(min(uint64(value), 0x3ff))
}

// Clip masks i to a bits-wide low field and sign-extends to 11 bits.
func (i I11) Clip(bits int) I11 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I11(uint64(i)&m^b) - I11(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I11) Bit(index int) I11 {
	if index < 0 {
		index = 11 + index
	}
	return (i >> I11(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I11) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 11 + index
	}
	bit := I11(1) << I11(index)
	*i = I11.cast((*i &^ bit) | ((I11(v) & 1) << I11(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I11) Bits(lo, hi int) I11 {
	p := 11
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I11((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I11(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I11) SetBits[Int Integer](lo, hi int, v Int) {
	p := 11
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I11((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I11.cast((*i &^ mask) | ((I11(v) << I11(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I11) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 11 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I11) At(lo int, hi ...int) Range[I11] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 11 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 11 + last
		}
	}
	return Range[I11]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (i I11) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I11) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 11 + lo
	}
	mask := I11(uint64(0xff) << lo)
	*i = I11.cast((*i &^ mask) | ((I11(v) << uint(lo)) & mask))
}

// U12 is an 12-bit unsigned integer.
type U12 uint16

// AsU12 returns a U12 representing v reduced to 12 bits.
func AsU12[Int Integer](v Int) U12 { return U12.cast(U12(v)) }

func (U12) nbits() int           { return 12 }
func (U12) width() (w [12]uint8) { return }
func (u U12) mask() U12          { return 0xfff }
func (u U12) cast() U12          { return u & u.mask() }

// Set assigns v reduced to 12 bits to u.
func (u *U12) Set[Int Integer](v Int) U12 { *u = U12(v).cast(); return *u }

// Add returns u+o reduced to 12 bits.
func (u U12) Add[Int Integer](o Int) U12 { return U12.cast(u + U12(o)) }

// Sub returns u-o reduced to 12 bits.
func (u U12) Sub[Int Integer](o Int) U12 { return U12.cast(u - U12(o)) }

// Inc returns u+1 reduced to 12 bits.
func (u U12) Inc() U12 { return U12.cast(u + 1) }

// Dec returns u-1 reduced to 12 bits.
func (u U12) Dec() U12 { return U12.cast(u - 1) }

// Mul returns u*o reduced to 12 bits.
func (u U12) Mul[Int Integer](o Int) U12 { return U12.cast(u * U12(o)) }

// Div returns u divided by o.
func (u U12) Div(o U12) U12 { return U12.cast(u / o) }

// Mod returns u modulo o.
func (u U12) Mod(o U12) U12 { return U12.cast(u % o) }

// And returns u&o reduced to 12 bits.
func (u U12) And[Int Integer](o Int) U12 { return U12.cast(u & U12(o)) }

// Or returns u|o reduced to 12 bits.
func (u U12) Or[Int Integer](o Int) U12 { return U12.cast(u | U12(o)) }

// Xor returns u^o reduced to 12 bits.
func (u U12) Xor[Int Integer](o Int) U12 { return U12.cast(u ^ U12(o)) }

// Shr returns u>>o reduced to 12 bits.
func (u U12) Shr[Int Integer](o Int) U12 { return U12.cast(u >> o) }

// Shl returns u<<o reduced to 12 bits.
func (u U12) Shl[Int Integer](o Int) U12 { return U12.cast(u << o) }

// Not returns bitwise complement of u reduced to 12 bits.
func (u U12) Not() U12 { return U12.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U12) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U12) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U12 value.
func (u U12) Signed() I12 { return I12.cast(I12(u)) }

// Clamp returns value saturated into the representable range of U12.
func (u U12) Clamp[Int Integer](value Int) U12 {
	return U12(min(uint64(max(value, 0)), 0xfff))
}

// Clip masks u to a bits-wide low field.
func (u U12) Clip(bits int) U12 {
	m := U12(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U12) Bit(index int) U12 {
	if index < 0 {
		index = 12 + index
	}
	return (u >> U12(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U12) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 12 + index
	}
	bit := U12(1) << U12(index)
	*u = U12.cast((*u &^ bit) | ((U12(v) & 1) << U12(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U12) Bits(lo, hi int) U12 {
	p := 12
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U12((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U12(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U12) SetBits[Int Integer](lo, hi int, v Int) {
	p := 12
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U12((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U12.cast((*u &^ mask) | ((U12(v) << U12(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U12) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 12 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U12) At(lo int, hi ...int) Range[U12] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 12 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 12 + last
		}
	}
	return Range[U12]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (u U12) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U12) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 12 + lo
	}
	mask := U12(uint64(0xff) << lo)
	*u = U12.cast((*u &^ mask) | ((U12(v) << uint(lo)) & mask))
}

// I12 is an 12-bit signed integer in two's complement.
type I12 int16

// AsI12 returns a I12 representing v reduced to 12 bits.
func AsI12[Int Integer](v Int) I12 { return I12.cast(I12(v)) }

func (I12) nbits() int           { return 12 }
func (I12) width() (w [12]uint8) { return }
func (i I12) cast() I12          { return i << 4 >> 4 }

// Set assigns v reduced to 12 bits to u.
func (i *I12) Set[Int Integer](v Int) I12 { *i = I12(v).cast(); return *i }

// Add returns i+o reduced to 12 bits.
func (i I12) Add[Int Integer](o Int) I12 { return I12.cast(i + I12(o)) }

// Sub returns i-o reduced to 12 bits.
func (i I12) Sub[Int Integer](o Int) I12 { return I12.cast(i - I12(o)) }

// Inc returns i+1 reduced to 12 bits.
func (i I12) Inc() I12 { return I12.cast(i + 1) }

// Dec returns i-1 reduced to 12 bits.
func (i I12) Dec() I12 { return I12.cast(i - 1) }

// Mul returns i*o reduced to 12 bits.
func (i I12) Mul[Int Integer](o Int) I12 { return I12.cast(i * I12(o)) }

// Div returns i divided by o.
func (i I12) Div(o I12) I12 { return I12.cast(i / o) }

// Mod returns i modulo o.
func (i I12) Mod(o I12) I12 { return I12.cast(i % o) }

// And returns i&o reduced to 12 bits.
func (i I12) And[Int Integer](o Int) I12 { return I12.cast(i & I12(o)) }

// Or returns i|o reduced to 12 bits.
func (i I12) Or[Int Integer](o Int) I12 { return I12.cast(i | I12(o)) }

// Xor returns i^o reduced to 12 bits.
func (i I12) Xor[Int Integer](o Int) I12 { return I12.cast(i ^ I12(o)) }

// Shr returns i>>o reduced to 12 bits.
func (i I12) Shr[Int Integer](o Int) I12 { return I12.cast(i >> o) }

// Shl returns i<<o reduced to 12 bits.
func (i I12) Shl[Int Integer](o Int) I12 { return I12.cast(i << o) }

// Not returns bitwise complement of i reduced to 12 bits.
func (i I12) Not() I12 { return I12.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I12) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I12) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U12 bit pattern.
func (i I12) Unsigned() U12 { return U12.cast(U12(i)) }

// Clamp returns value saturated into the representable range of I12.
func (i I12) Clamp[Int Integer](value Int) I12 {
	if value < 0 {
		return I12(max(int64(value), -2048))
	}
	return I12(min(uint64(value), 0x7ff))
}

// Clip masks i to a bits-wide low field and sign-extends to 12 bits.
func (i I12) Clip(bits int) I12 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I12(uint64(i)&m^b) - I12(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I12) Bit(index int) I12 {
	if index < 0 {
		index = 12 + index
	}
	return (i >> I12(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I12) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 12 + index
	}
	bit := I12(1) << I12(index)
	*i = I12.cast((*i &^ bit) | ((I12(v) & 1) << I12(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I12) Bits(lo, hi int) I12 {
	p := 12
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I12((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I12(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I12) SetBits[Int Integer](lo, hi int, v Int) {
	p := 12
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I12((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I12.cast((*i &^ mask) | ((I12(v) << I12(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I12) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 12 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I12) At(lo int, hi ...int) Range[I12] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 12 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 12 + last
		}
	}
	return Range[I12]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (i I12) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I12) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 12 + lo
	}
	mask := I12(uint64(0xff) << lo)
	*i = I12.cast((*i &^ mask) | ((I12(v) << uint(lo)) & mask))
}

// U13 is an 13-bit unsigned integer.
type U13 uint16

// AsU13 returns a U13 representing v reduced to 13 bits.
func AsU13[Int Integer](v Int) U13 { return U13.cast(U13(v)) }

func (U13) nbits() int           { return 13 }
func (U13) width() (w [13]uint8) { return }
func (u U13) mask() U13          { return 0x1fff }
func (u U13) cast() U13          { return u & u.mask() }

// Set assigns v reduced to 13 bits to u.
func (u *U13) Set[Int Integer](v Int) U13 { *u = U13(v).cast(); return *u }

// Add returns u+o reduced to 13 bits.
func (u U13) Add[Int Integer](o Int) U13 { return U13.cast(u + U13(o)) }

// Sub returns u-o reduced to 13 bits.
func (u U13) Sub[Int Integer](o Int) U13 { return U13.cast(u - U13(o)) }

// Inc returns u+1 reduced to 13 bits.
func (u U13) Inc() U13 { return U13.cast(u + 1) }

// Dec returns u-1 reduced to 13 bits.
func (u U13) Dec() U13 { return U13.cast(u - 1) }

// Mul returns u*o reduced to 13 bits.
func (u U13) Mul[Int Integer](o Int) U13 { return U13.cast(u * U13(o)) }

// Div returns u divided by o.
func (u U13) Div(o U13) U13 { return U13.cast(u / o) }

// Mod returns u modulo o.
func (u U13) Mod(o U13) U13 { return U13.cast(u % o) }

// And returns u&o reduced to 13 bits.
func (u U13) And[Int Integer](o Int) U13 { return U13.cast(u & U13(o)) }

// Or returns u|o reduced to 13 bits.
func (u U13) Or[Int Integer](o Int) U13 { return U13.cast(u | U13(o)) }

// Xor returns u^o reduced to 13 bits.
func (u U13) Xor[Int Integer](o Int) U13 { return U13.cast(u ^ U13(o)) }

// Shr returns u>>o reduced to 13 bits.
func (u U13) Shr[Int Integer](o Int) U13 { return U13.cast(u >> o) }

// Shl returns u<<o reduced to 13 bits.
func (u U13) Shl[Int Integer](o Int) U13 { return U13.cast(u << o) }

// Not returns bitwise complement of u reduced to 13 bits.
func (u U13) Not() U13 { return U13.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U13) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U13) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U13 value.
func (u U13) Signed() I13 { return I13.cast(I13(u)) }

// Clamp returns value saturated into the representable range of U13.
func (u U13) Clamp[Int Integer](value Int) U13 {
	return U13(min(uint64(max(value, 0)), 0x1fff))
}

// Clip masks u to a bits-wide low field.
func (u U13) Clip(bits int) U13 {
	m := U13(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U13) Bit(index int) U13 {
	if index < 0 {
		index = 13 + index
	}
	return (u >> U13(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U13) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 13 + index
	}
	bit := U13(1) << U13(index)
	*u = U13.cast((*u &^ bit) | ((U13(v) & 1) << U13(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U13) Bits(lo, hi int) U13 {
	p := 13
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U13((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U13(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U13) SetBits[Int Integer](lo, hi int, v Int) {
	p := 13
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U13((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U13.cast((*u &^ mask) | ((U13(v) << U13(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U13) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 13 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U13) At(lo int, hi ...int) Range[U13] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 13 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 13 + last
		}
	}
	return Range[U13]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (u U13) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U13) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 13 + lo
	}
	mask := U13(uint64(0xff) << lo)
	*u = U13.cast((*u &^ mask) | ((U13(v) << uint(lo)) & mask))
}

// I13 is an 13-bit signed integer in two's complement.
type I13 int16

// AsI13 returns a I13 representing v reduced to 13 bits.
func AsI13[Int Integer](v Int) I13 { return I13.cast(I13(v)) }

func (I13) nbits() int           { return 13 }
func (I13) width() (w [13]uint8) { return }
func (i I13) cast() I13          { return i << 3 >> 3 }

// Set assigns v reduced to 13 bits to u.
func (i *I13) Set[Int Integer](v Int) I13 { *i = I13(v).cast(); return *i }

// Add returns i+o reduced to 13 bits.
func (i I13) Add[Int Integer](o Int) I13 { return I13.cast(i + I13(o)) }

// Sub returns i-o reduced to 13 bits.
func (i I13) Sub[Int Integer](o Int) I13 { return I13.cast(i - I13(o)) }

// Inc returns i+1 reduced to 13 bits.
func (i I13) Inc() I13 { return I13.cast(i + 1) }

// Dec returns i-1 reduced to 13 bits.
func (i I13) Dec() I13 { return I13.cast(i - 1) }

// Mul returns i*o reduced to 13 bits.
func (i I13) Mul[Int Integer](o Int) I13 { return I13.cast(i * I13(o)) }

// Div returns i divided by o.
func (i I13) Div(o I13) I13 { return I13.cast(i / o) }

// Mod returns i modulo o.
func (i I13) Mod(o I13) I13 { return I13.cast(i % o) }

// And returns i&o reduced to 13 bits.
func (i I13) And[Int Integer](o Int) I13 { return I13.cast(i & I13(o)) }

// Or returns i|o reduced to 13 bits.
func (i I13) Or[Int Integer](o Int) I13 { return I13.cast(i | I13(o)) }

// Xor returns i^o reduced to 13 bits.
func (i I13) Xor[Int Integer](o Int) I13 { return I13.cast(i ^ I13(o)) }

// Shr returns i>>o reduced to 13 bits.
func (i I13) Shr[Int Integer](o Int) I13 { return I13.cast(i >> o) }

// Shl returns i<<o reduced to 13 bits.
func (i I13) Shl[Int Integer](o Int) I13 { return I13.cast(i << o) }

// Not returns bitwise complement of i reduced to 13 bits.
func (i I13) Not() I13 { return I13.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I13) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I13) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U13 bit pattern.
func (i I13) Unsigned() U13 { return U13.cast(U13(i)) }

// Clamp returns value saturated into the representable range of I13.
func (i I13) Clamp[Int Integer](value Int) I13 {
	if value < 0 {
		return I13(max(int64(value), -4096))
	}
	return I13(min(uint64(value), 0xfff))
}

// Clip masks i to a bits-wide low field and sign-extends to 13 bits.
func (i I13) Clip(bits int) I13 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I13(uint64(i)&m^b) - I13(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I13) Bit(index int) I13 {
	if index < 0 {
		index = 13 + index
	}
	return (i >> I13(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I13) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 13 + index
	}
	bit := I13(1) << I13(index)
	*i = I13.cast((*i &^ bit) | ((I13(v) & 1) << I13(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I13) Bits(lo, hi int) I13 {
	p := 13
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I13((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I13(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I13) SetBits[Int Integer](lo, hi int, v Int) {
	p := 13
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I13((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I13.cast((*i &^ mask) | ((I13(v) << I13(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I13) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 13 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I13) At(lo int, hi ...int) Range[I13] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 13 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 13 + last
		}
	}
	return Range[I13]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (i I13) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I13) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 13 + lo
	}
	mask := I13(uint64(0xff) << lo)
	*i = I13.cast((*i &^ mask) | ((I13(v) << uint(lo)) & mask))
}

// U14 is an 14-bit unsigned integer.
type U14 uint16

// AsU14 returns a U14 representing v reduced to 14 bits.
func AsU14[Int Integer](v Int) U14 { return U14.cast(U14(v)) }

func (U14) nbits() int           { return 14 }
func (U14) width() (w [14]uint8) { return }
func (u U14) mask() U14          { return 0x3fff }
func (u U14) cast() U14          { return u & u.mask() }

// Set assigns v reduced to 14 bits to u.
func (u *U14) Set[Int Integer](v Int) U14 { *u = U14(v).cast(); return *u }

// Add returns u+o reduced to 14 bits.
func (u U14) Add[Int Integer](o Int) U14 { return U14.cast(u + U14(o)) }

// Sub returns u-o reduced to 14 bits.
func (u U14) Sub[Int Integer](o Int) U14 { return U14.cast(u - U14(o)) }

// Inc returns u+1 reduced to 14 bits.
func (u U14) Inc() U14 { return U14.cast(u + 1) }

// Dec returns u-1 reduced to 14 bits.
func (u U14) Dec() U14 { return U14.cast(u - 1) }

// Mul returns u*o reduced to 14 bits.
func (u U14) Mul[Int Integer](o Int) U14 { return U14.cast(u * U14(o)) }

// Div returns u divided by o.
func (u U14) Div(o U14) U14 { return U14.cast(u / o) }

// Mod returns u modulo o.
func (u U14) Mod(o U14) U14 { return U14.cast(u % o) }

// And returns u&o reduced to 14 bits.
func (u U14) And[Int Integer](o Int) U14 { return U14.cast(u & U14(o)) }

// Or returns u|o reduced to 14 bits.
func (u U14) Or[Int Integer](o Int) U14 { return U14.cast(u | U14(o)) }

// Xor returns u^o reduced to 14 bits.
func (u U14) Xor[Int Integer](o Int) U14 { return U14.cast(u ^ U14(o)) }

// Shr returns u>>o reduced to 14 bits.
func (u U14) Shr[Int Integer](o Int) U14 { return U14.cast(u >> o) }

// Shl returns u<<o reduced to 14 bits.
func (u U14) Shl[Int Integer](o Int) U14 { return U14.cast(u << o) }

// Not returns bitwise complement of u reduced to 14 bits.
func (u U14) Not() U14 { return U14.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U14) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U14) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U14 value.
func (u U14) Signed() I14 { return I14.cast(I14(u)) }

// Clamp returns value saturated into the representable range of U14.
func (u U14) Clamp[Int Integer](value Int) U14 {
	return U14(min(uint64(max(value, 0)), 0x3fff))
}

// Clip masks u to a bits-wide low field.
func (u U14) Clip(bits int) U14 {
	m := U14(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U14) Bit(index int) U14 {
	if index < 0 {
		index = 14 + index
	}
	return (u >> U14(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U14) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 14 + index
	}
	bit := U14(1) << U14(index)
	*u = U14.cast((*u &^ bit) | ((U14(v) & 1) << U14(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U14) Bits(lo, hi int) U14 {
	p := 14
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U14((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U14(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U14) SetBits[Int Integer](lo, hi int, v Int) {
	p := 14
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U14((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U14.cast((*u &^ mask) | ((U14(v) << U14(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U14) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 14 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U14) At(lo int, hi ...int) Range[U14] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 14 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 14 + last
		}
	}
	return Range[U14]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (u U14) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U14) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 14 + lo
	}
	mask := U14(uint64(0xff) << lo)
	*u = U14.cast((*u &^ mask) | ((U14(v) << uint(lo)) & mask))
}

// I14 is an 14-bit signed integer in two's complement.
type I14 int16

// AsI14 returns a I14 representing v reduced to 14 bits.
func AsI14[Int Integer](v Int) I14 { return I14.cast(I14(v)) }

func (I14) nbits() int           { return 14 }
func (I14) width() (w [14]uint8) { return }
func (i I14) cast() I14          { return i << 2 >> 2 }

// Set assigns v reduced to 14 bits to u.
func (i *I14) Set[Int Integer](v Int) I14 { *i = I14(v).cast(); return *i }

// Add returns i+o reduced to 14 bits.
func (i I14) Add[Int Integer](o Int) I14 { return I14.cast(i + I14(o)) }

// Sub returns i-o reduced to 14 bits.
func (i I14) Sub[Int Integer](o Int) I14 { return I14.cast(i - I14(o)) }

// Inc returns i+1 reduced to 14 bits.
func (i I14) Inc() I14 { return I14.cast(i + 1) }

// Dec returns i-1 reduced to 14 bits.
func (i I14) Dec() I14 { return I14.cast(i - 1) }

// Mul returns i*o reduced to 14 bits.
func (i I14) Mul[Int Integer](o Int) I14 { return I14.cast(i * I14(o)) }

// Div returns i divided by o.
func (i I14) Div(o I14) I14 { return I14.cast(i / o) }

// Mod returns i modulo o.
func (i I14) Mod(o I14) I14 { return I14.cast(i % o) }

// And returns i&o reduced to 14 bits.
func (i I14) And[Int Integer](o Int) I14 { return I14.cast(i & I14(o)) }

// Or returns i|o reduced to 14 bits.
func (i I14) Or[Int Integer](o Int) I14 { return I14.cast(i | I14(o)) }

// Xor returns i^o reduced to 14 bits.
func (i I14) Xor[Int Integer](o Int) I14 { return I14.cast(i ^ I14(o)) }

// Shr returns i>>o reduced to 14 bits.
func (i I14) Shr[Int Integer](o Int) I14 { return I14.cast(i >> o) }

// Shl returns i<<o reduced to 14 bits.
func (i I14) Shl[Int Integer](o Int) I14 { return I14.cast(i << o) }

// Not returns bitwise complement of i reduced to 14 bits.
func (i I14) Not() I14 { return I14.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I14) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I14) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U14 bit pattern.
func (i I14) Unsigned() U14 { return U14.cast(U14(i)) }

// Clamp returns value saturated into the representable range of I14.
func (i I14) Clamp[Int Integer](value Int) I14 {
	if value < 0 {
		return I14(max(int64(value), -8192))
	}
	return I14(min(uint64(value), 0x1fff))
}

// Clip masks i to a bits-wide low field and sign-extends to 14 bits.
func (i I14) Clip(bits int) I14 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I14(uint64(i)&m^b) - I14(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I14) Bit(index int) I14 {
	if index < 0 {
		index = 14 + index
	}
	return (i >> I14(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I14) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 14 + index
	}
	bit := I14(1) << I14(index)
	*i = I14.cast((*i &^ bit) | ((I14(v) & 1) << I14(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I14) Bits(lo, hi int) I14 {
	p := 14
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I14((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I14(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I14) SetBits[Int Integer](lo, hi int, v Int) {
	p := 14
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I14((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I14.cast((*i &^ mask) | ((I14(v) << I14(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I14) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 14 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I14) At(lo int, hi ...int) Range[I14] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 14 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 14 + last
		}
	}
	return Range[I14]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (i I14) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I14) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 14 + lo
	}
	mask := I14(uint64(0xff) << lo)
	*i = I14.cast((*i &^ mask) | ((I14(v) << uint(lo)) & mask))
}

// U15 is an 15-bit unsigned integer.
type U15 uint16

// AsU15 returns a U15 representing v reduced to 15 bits.
func AsU15[Int Integer](v Int) U15 { return U15.cast(U15(v)) }

func (U15) nbits() int           { return 15 }
func (U15) width() (w [15]uint8) { return }
func (u U15) mask() U15          { return 0x7fff }
func (u U15) cast() U15          { return u & u.mask() }

// Set assigns v reduced to 15 bits to u.
func (u *U15) Set[Int Integer](v Int) U15 { *u = U15(v).cast(); return *u }

// Add returns u+o reduced to 15 bits.
func (u U15) Add[Int Integer](o Int) U15 { return U15.cast(u + U15(o)) }

// Sub returns u-o reduced to 15 bits.
func (u U15) Sub[Int Integer](o Int) U15 { return U15.cast(u - U15(o)) }

// Inc returns u+1 reduced to 15 bits.
func (u U15) Inc() U15 { return U15.cast(u + 1) }

// Dec returns u-1 reduced to 15 bits.
func (u U15) Dec() U15 { return U15.cast(u - 1) }

// Mul returns u*o reduced to 15 bits.
func (u U15) Mul[Int Integer](o Int) U15 { return U15.cast(u * U15(o)) }

// Div returns u divided by o.
func (u U15) Div(o U15) U15 { return U15.cast(u / o) }

// Mod returns u modulo o.
func (u U15) Mod(o U15) U15 { return U15.cast(u % o) }

// And returns u&o reduced to 15 bits.
func (u U15) And[Int Integer](o Int) U15 { return U15.cast(u & U15(o)) }

// Or returns u|o reduced to 15 bits.
func (u U15) Or[Int Integer](o Int) U15 { return U15.cast(u | U15(o)) }

// Xor returns u^o reduced to 15 bits.
func (u U15) Xor[Int Integer](o Int) U15 { return U15.cast(u ^ U15(o)) }

// Shr returns u>>o reduced to 15 bits.
func (u U15) Shr[Int Integer](o Int) U15 { return U15.cast(u >> o) }

// Shl returns u<<o reduced to 15 bits.
func (u U15) Shl[Int Integer](o Int) U15 { return U15.cast(u << o) }

// Not returns bitwise complement of u reduced to 15 bits.
func (u U15) Not() U15 { return U15.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U15) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U15) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U15 value.
func (u U15) Signed() I15 { return I15.cast(I15(u)) }

// Clamp returns value saturated into the representable range of U15.
func (u U15) Clamp[Int Integer](value Int) U15 {
	return U15(min(uint64(max(value, 0)), 0x7fff))
}

// Clip masks u to a bits-wide low field.
func (u U15) Clip(bits int) U15 {
	m := U15(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U15) Bit(index int) U15 {
	if index < 0 {
		index = 15 + index
	}
	return (u >> U15(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U15) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 15 + index
	}
	bit := U15(1) << U15(index)
	*u = U15.cast((*u &^ bit) | ((U15(v) & 1) << U15(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U15) Bits(lo, hi int) U15 {
	p := 15
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U15((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U15(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U15) SetBits[Int Integer](lo, hi int, v Int) {
	p := 15
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U15((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U15.cast((*u &^ mask) | ((U15(v) << U15(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U15) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 15 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U15) At(lo int, hi ...int) Range[U15] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 15 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 15 + last
		}
	}
	return Range[U15]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (u U15) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U15) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 15 + lo
	}
	mask := U15(uint64(0xff) << lo)
	*u = U15.cast((*u &^ mask) | ((U15(v) << uint(lo)) & mask))
}

// I15 is an 15-bit signed integer in two's complement.
type I15 int16

// AsI15 returns a I15 representing v reduced to 15 bits.
func AsI15[Int Integer](v Int) I15 { return I15.cast(I15(v)) }

func (I15) nbits() int           { return 15 }
func (I15) width() (w [15]uint8) { return }
func (i I15) cast() I15          { return i << 1 >> 1 }

// Set assigns v reduced to 15 bits to u.
func (i *I15) Set[Int Integer](v Int) I15 { *i = I15(v).cast(); return *i }

// Add returns i+o reduced to 15 bits.
func (i I15) Add[Int Integer](o Int) I15 { return I15.cast(i + I15(o)) }

// Sub returns i-o reduced to 15 bits.
func (i I15) Sub[Int Integer](o Int) I15 { return I15.cast(i - I15(o)) }

// Inc returns i+1 reduced to 15 bits.
func (i I15) Inc() I15 { return I15.cast(i + 1) }

// Dec returns i-1 reduced to 15 bits.
func (i I15) Dec() I15 { return I15.cast(i - 1) }

// Mul returns i*o reduced to 15 bits.
func (i I15) Mul[Int Integer](o Int) I15 { return I15.cast(i * I15(o)) }

// Div returns i divided by o.
func (i I15) Div(o I15) I15 { return I15.cast(i / o) }

// Mod returns i modulo o.
func (i I15) Mod(o I15) I15 { return I15.cast(i % o) }

// And returns i&o reduced to 15 bits.
func (i I15) And[Int Integer](o Int) I15 { return I15.cast(i & I15(o)) }

// Or returns i|o reduced to 15 bits.
func (i I15) Or[Int Integer](o Int) I15 { return I15.cast(i | I15(o)) }

// Xor returns i^o reduced to 15 bits.
func (i I15) Xor[Int Integer](o Int) I15 { return I15.cast(i ^ I15(o)) }

// Shr returns i>>o reduced to 15 bits.
func (i I15) Shr[Int Integer](o Int) I15 { return I15.cast(i >> o) }

// Shl returns i<<o reduced to 15 bits.
func (i I15) Shl[Int Integer](o Int) I15 { return I15.cast(i << o) }

// Not returns bitwise complement of i reduced to 15 bits.
func (i I15) Not() I15 { return I15.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I15) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I15) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U15 bit pattern.
func (i I15) Unsigned() U15 { return U15.cast(U15(i)) }

// Clamp returns value saturated into the representable range of I15.
func (i I15) Clamp[Int Integer](value Int) I15 {
	if value < 0 {
		return I15(max(int64(value), -16384))
	}
	return I15(min(uint64(value), 0x3fff))
}

// Clip masks i to a bits-wide low field and sign-extends to 15 bits.
func (i I15) Clip(bits int) I15 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I15(uint64(i)&m^b) - I15(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I15) Bit(index int) I15 {
	if index < 0 {
		index = 15 + index
	}
	return (i >> I15(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I15) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 15 + index
	}
	bit := I15(1) << I15(index)
	*i = I15.cast((*i &^ bit) | ((I15(v) & 1) << I15(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I15) Bits(lo, hi int) I15 {
	p := 15
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I15((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I15(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I15) SetBits[Int Integer](lo, hi int, v Int) {
	p := 15
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I15((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I15.cast((*i &^ mask) | ((I15(v) << I15(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I15) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 15 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I15) At(lo int, hi ...int) Range[I15] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 15 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 15 + last
		}
	}
	return Range[I15]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (i I15) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I15) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 15 + lo
	}
	mask := I15(uint64(0xff) << lo)
	*i = I15.cast((*i &^ mask) | ((I15(v) << uint(lo)) & mask))
}

// U16 is an 16-bit unsigned integer.
type U16 uint16

// AsU16 returns a U16 representing v reduced to 16 bits.
func AsU16[Int Integer](v Int) U16 { return U16.cast(U16(v)) }

func (U16) nbits() int           { return 16 }
func (U16) width() (w [16]uint8) { return }
func (u U16) mask() U16          { return 0xffff }
func (u U16) cast() U16          { return u & u.mask() }

// Set assigns v reduced to 16 bits to u.
func (u *U16) Set[Int Integer](v Int) U16 { *u = U16(v).cast(); return *u }

// Add returns u+o reduced to 16 bits.
func (u U16) Add[Int Integer](o Int) U16 { return U16.cast(u + U16(o)) }

// Sub returns u-o reduced to 16 bits.
func (u U16) Sub[Int Integer](o Int) U16 { return U16.cast(u - U16(o)) }

// Inc returns u+1 reduced to 16 bits.
func (u U16) Inc() U16 { return U16.cast(u + 1) }

// Dec returns u-1 reduced to 16 bits.
func (u U16) Dec() U16 { return U16.cast(u - 1) }

// Mul returns u*o reduced to 16 bits.
func (u U16) Mul[Int Integer](o Int) U16 { return U16.cast(u * U16(o)) }

// Div returns u divided by o.
func (u U16) Div(o U16) U16 { return U16.cast(u / o) }

// Mod returns u modulo o.
func (u U16) Mod(o U16) U16 { return U16.cast(u % o) }

// And returns u&o reduced to 16 bits.
func (u U16) And[Int Integer](o Int) U16 { return U16.cast(u & U16(o)) }

// Or returns u|o reduced to 16 bits.
func (u U16) Or[Int Integer](o Int) U16 { return U16.cast(u | U16(o)) }

// Xor returns u^o reduced to 16 bits.
func (u U16) Xor[Int Integer](o Int) U16 { return U16.cast(u ^ U16(o)) }

// Shr returns u>>o reduced to 16 bits.
func (u U16) Shr[Int Integer](o Int) U16 { return U16.cast(u >> o) }

// Shl returns u<<o reduced to 16 bits.
func (u U16) Shl[Int Integer](o Int) U16 { return U16.cast(u << o) }

// Not returns bitwise complement of u reduced to 16 bits.
func (u U16) Not() U16 { return U16.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U16) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U16) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U16 value.
func (u U16) Signed() I16 { return I16.cast(I16(u)) }

// Clamp returns value saturated into the representable range of U16.
func (u U16) Clamp[Int Integer](value Int) U16 {
	return U16(min(uint64(max(value, 0)), 0xffff))
}

// Clip masks u to a bits-wide low field.
func (u U16) Clip(bits int) U16 {
	m := U16(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U16) Bit(index int) U16 {
	if index < 0 {
		index = 16 + index
	}
	return (u >> U16(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U16) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 16 + index
	}
	bit := U16(1) << U16(index)
	*u = U16.cast((*u &^ bit) | ((U16(v) & 1) << U16(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U16) Bits(lo, hi int) U16 {
	p := 16
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U16((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U16(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U16) SetBits[Int Integer](lo, hi int, v Int) {
	p := 16
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U16((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U16.cast((*u &^ mask) | ((U16(v) << U16(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U16) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 16 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U16) At(lo int, hi ...int) Range[U16] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 16 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 16 + last
		}
	}
	return Range[U16]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (u U16) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U16) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 16 + lo
	}
	mask := U16(uint64(0xff) << lo)
	*u = U16.cast((*u &^ mask) | ((U16(v) << uint(lo)) & mask))
}

// I16 is an 16-bit signed integer in two's complement.
type I16 int16

// AsI16 returns a I16 representing v reduced to 16 bits.
func AsI16[Int Integer](v Int) I16 { return I16.cast(I16(v)) }

func (I16) nbits() int           { return 16 }
func (I16) width() (w [16]uint8) { return }
func (i I16) cast() I16          { return i }

// Set assigns v reduced to 16 bits to u.
func (i *I16) Set[Int Integer](v Int) I16 { *i = I16(v).cast(); return *i }

// Add returns i+o reduced to 16 bits.
func (i I16) Add[Int Integer](o Int) I16 { return I16.cast(i + I16(o)) }

// Sub returns i-o reduced to 16 bits.
func (i I16) Sub[Int Integer](o Int) I16 { return I16.cast(i - I16(o)) }

// Inc returns i+1 reduced to 16 bits.
func (i I16) Inc() I16 { return I16.cast(i + 1) }

// Dec returns i-1 reduced to 16 bits.
func (i I16) Dec() I16 { return I16.cast(i - 1) }

// Mul returns i*o reduced to 16 bits.
func (i I16) Mul[Int Integer](o Int) I16 { return I16.cast(i * I16(o)) }

// Div returns i divided by o.
func (i I16) Div(o I16) I16 { return I16.cast(i / o) }

// Mod returns i modulo o.
func (i I16) Mod(o I16) I16 { return I16.cast(i % o) }

// And returns i&o reduced to 16 bits.
func (i I16) And[Int Integer](o Int) I16 { return I16.cast(i & I16(o)) }

// Or returns i|o reduced to 16 bits.
func (i I16) Or[Int Integer](o Int) I16 { return I16.cast(i | I16(o)) }

// Xor returns i^o reduced to 16 bits.
func (i I16) Xor[Int Integer](o Int) I16 { return I16.cast(i ^ I16(o)) }

// Shr returns i>>o reduced to 16 bits.
func (i I16) Shr[Int Integer](o Int) I16 { return I16.cast(i >> o) }

// Shl returns i<<o reduced to 16 bits.
func (i I16) Shl[Int Integer](o Int) I16 { return I16.cast(i << o) }

// Not returns bitwise complement of i reduced to 16 bits.
func (i I16) Not() I16 { return I16.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I16) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I16) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U16 bit pattern.
func (i I16) Unsigned() U16 { return U16.cast(U16(i)) }

// Clamp returns value saturated into the representable range of I16.
func (i I16) Clamp[Int Integer](value Int) I16 {
	if value < 0 {
		return I16(max(int64(value), -32768))
	}
	return I16(min(uint64(value), 0x7fff))
}

// Clip masks i to a bits-wide low field and sign-extends to 16 bits.
func (i I16) Clip(bits int) I16 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I16(uint64(i)&m^b) - I16(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I16) Bit(index int) I16 {
	if index < 0 {
		index = 16 + index
	}
	return (i >> I16(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I16) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 16 + index
	}
	bit := I16(1) << I16(index)
	*i = I16.cast((*i &^ bit) | ((I16(v) & 1) << I16(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I16) Bits(lo, hi int) I16 {
	p := 16
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I16((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I16(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I16) SetBits[Int Integer](lo, hi int, v Int) {
	p := 16
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I16((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I16.cast((*i &^ mask) | ((I16(v) << I16(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I16) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 16 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I16) At(lo int, hi ...int) Range[I16] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 16 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 16 + last
		}
	}
	return Range[I16]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (i I16) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I16) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 16 + lo
	}
	mask := I16(uint64(0xff) << lo)
	*i = I16.cast((*i &^ mask) | ((I16(v) << uint(lo)) & mask))
}

// U17 is an 17-bit unsigned integer.
type U17 uint32

// AsU17 returns a U17 representing v reduced to 17 bits.
func AsU17[Int Integer](v Int) U17 { return U17.cast(U17(v)) }

func (U17) nbits() int           { return 17 }
func (U17) width() (w [17]uint8) { return }
func (u U17) mask() U17          { return 0x1ffff }
func (u U17) cast() U17          { return u & u.mask() }

// Set assigns v reduced to 17 bits to u.
func (u *U17) Set[Int Integer](v Int) U17 { *u = U17(v).cast(); return *u }

// Add returns u+o reduced to 17 bits.
func (u U17) Add[Int Integer](o Int) U17 { return U17.cast(u + U17(o)) }

// Sub returns u-o reduced to 17 bits.
func (u U17) Sub[Int Integer](o Int) U17 { return U17.cast(u - U17(o)) }

// Inc returns u+1 reduced to 17 bits.
func (u U17) Inc() U17 { return U17.cast(u + 1) }

// Dec returns u-1 reduced to 17 bits.
func (u U17) Dec() U17 { return U17.cast(u - 1) }

// Mul returns u*o reduced to 17 bits.
func (u U17) Mul[Int Integer](o Int) U17 { return U17.cast(u * U17(o)) }

// Div returns u divided by o.
func (u U17) Div(o U17) U17 { return U17.cast(u / o) }

// Mod returns u modulo o.
func (u U17) Mod(o U17) U17 { return U17.cast(u % o) }

// And returns u&o reduced to 17 bits.
func (u U17) And[Int Integer](o Int) U17 { return U17.cast(u & U17(o)) }

// Or returns u|o reduced to 17 bits.
func (u U17) Or[Int Integer](o Int) U17 { return U17.cast(u | U17(o)) }

// Xor returns u^o reduced to 17 bits.
func (u U17) Xor[Int Integer](o Int) U17 { return U17.cast(u ^ U17(o)) }

// Shr returns u>>o reduced to 17 bits.
func (u U17) Shr[Int Integer](o Int) U17 { return U17.cast(u >> o) }

// Shl returns u<<o reduced to 17 bits.
func (u U17) Shl[Int Integer](o Int) U17 { return U17.cast(u << o) }

// Not returns bitwise complement of u reduced to 17 bits.
func (u U17) Not() U17 { return U17.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U17) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U17) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U17 value.
func (u U17) Signed() I17 { return I17.cast(I17(u)) }

// Clamp returns value saturated into the representable range of U17.
func (u U17) Clamp[Int Integer](value Int) U17 {
	return U17(min(uint64(max(value, 0)), 0x1ffff))
}

// Clip masks u to a bits-wide low field.
func (u U17) Clip(bits int) U17 {
	m := U17(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U17) Bit(index int) U17 {
	if index < 0 {
		index = 17 + index
	}
	return (u >> U17(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U17) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 17 + index
	}
	bit := U17(1) << U17(index)
	*u = U17.cast((*u &^ bit) | ((U17(v) & 1) << U17(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U17) Bits(lo, hi int) U17 {
	p := 17
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U17((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U17(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U17) SetBits[Int Integer](lo, hi int, v Int) {
	p := 17
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U17((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U17.cast((*u &^ mask) | ((U17(v) << U17(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U17) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 17 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U17) At(lo int, hi ...int) Range[U17] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 17 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 17 + last
		}
	}
	return Range[U17]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 15}
}

// Byte returns the byte at index idx.
func (u U17) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U17) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 17 + lo
	}
	mask := U17(uint64(0xff) << lo)
	*u = U17.cast((*u &^ mask) | ((U17(v) << uint(lo)) & mask))
}

// I17 is an 17-bit signed integer in two's complement.
type I17 int32

// AsI17 returns a I17 representing v reduced to 17 bits.
func AsI17[Int Integer](v Int) I17 { return I17.cast(I17(v)) }

func (I17) nbits() int           { return 17 }
func (I17) width() (w [17]uint8) { return }
func (i I17) cast() I17          { return i << 15 >> 15 }

// Set assigns v reduced to 17 bits to u.
func (i *I17) Set[Int Integer](v Int) I17 { *i = I17(v).cast(); return *i }

// Add returns i+o reduced to 17 bits.
func (i I17) Add[Int Integer](o Int) I17 { return I17.cast(i + I17(o)) }

// Sub returns i-o reduced to 17 bits.
func (i I17) Sub[Int Integer](o Int) I17 { return I17.cast(i - I17(o)) }

// Inc returns i+1 reduced to 17 bits.
func (i I17) Inc() I17 { return I17.cast(i + 1) }

// Dec returns i-1 reduced to 17 bits.
func (i I17) Dec() I17 { return I17.cast(i - 1) }

// Mul returns i*o reduced to 17 bits.
func (i I17) Mul[Int Integer](o Int) I17 { return I17.cast(i * I17(o)) }

// Div returns i divided by o.
func (i I17) Div(o I17) I17 { return I17.cast(i / o) }

// Mod returns i modulo o.
func (i I17) Mod(o I17) I17 { return I17.cast(i % o) }

// And returns i&o reduced to 17 bits.
func (i I17) And[Int Integer](o Int) I17 { return I17.cast(i & I17(o)) }

// Or returns i|o reduced to 17 bits.
func (i I17) Or[Int Integer](o Int) I17 { return I17.cast(i | I17(o)) }

// Xor returns i^o reduced to 17 bits.
func (i I17) Xor[Int Integer](o Int) I17 { return I17.cast(i ^ I17(o)) }

// Shr returns i>>o reduced to 17 bits.
func (i I17) Shr[Int Integer](o Int) I17 { return I17.cast(i >> o) }

// Shl returns i<<o reduced to 17 bits.
func (i I17) Shl[Int Integer](o Int) I17 { return I17.cast(i << o) }

// Not returns bitwise complement of i reduced to 17 bits.
func (i I17) Not() I17 { return I17.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I17) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I17) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U17 bit pattern.
func (i I17) Unsigned() U17 { return U17.cast(U17(i)) }

// Clamp returns value saturated into the representable range of I17.
func (i I17) Clamp[Int Integer](value Int) I17 {
	if value < 0 {
		return I17(max(int64(value), -65536))
	}
	return I17(min(uint64(value), 0xffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 17 bits.
func (i I17) Clip(bits int) I17 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I17(uint64(i)&m^b) - I17(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I17) Bit(index int) I17 {
	if index < 0 {
		index = 17 + index
	}
	return (i >> I17(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I17) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 17 + index
	}
	bit := I17(1) << I17(index)
	*i = I17.cast((*i &^ bit) | ((I17(v) & 1) << I17(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I17) Bits(lo, hi int) I17 {
	p := 17
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I17((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I17(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I17) SetBits[Int Integer](lo, hi int, v Int) {
	p := 17
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I17((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I17.cast((*i &^ mask) | ((I17(v) << I17(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I17) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 17 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I17) At(lo int, hi ...int) Range[I17] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 17 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 17 + last
		}
	}
	return Range[I17]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 15}
}

// Byte returns the byte at index idx.
func (i I17) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I17) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 17 + lo
	}
	mask := I17(uint64(0xff) << lo)
	*i = I17.cast((*i &^ mask) | ((I17(v) << uint(lo)) & mask))
}

// U18 is an 18-bit unsigned integer.
type U18 uint32

// AsU18 returns a U18 representing v reduced to 18 bits.
func AsU18[Int Integer](v Int) U18 { return U18.cast(U18(v)) }

func (U18) nbits() int           { return 18 }
func (U18) width() (w [18]uint8) { return }
func (u U18) mask() U18          { return 0x3ffff }
func (u U18) cast() U18          { return u & u.mask() }

// Set assigns v reduced to 18 bits to u.
func (u *U18) Set[Int Integer](v Int) U18 { *u = U18(v).cast(); return *u }

// Add returns u+o reduced to 18 bits.
func (u U18) Add[Int Integer](o Int) U18 { return U18.cast(u + U18(o)) }

// Sub returns u-o reduced to 18 bits.
func (u U18) Sub[Int Integer](o Int) U18 { return U18.cast(u - U18(o)) }

// Inc returns u+1 reduced to 18 bits.
func (u U18) Inc() U18 { return U18.cast(u + 1) }

// Dec returns u-1 reduced to 18 bits.
func (u U18) Dec() U18 { return U18.cast(u - 1) }

// Mul returns u*o reduced to 18 bits.
func (u U18) Mul[Int Integer](o Int) U18 { return U18.cast(u * U18(o)) }

// Div returns u divided by o.
func (u U18) Div(o U18) U18 { return U18.cast(u / o) }

// Mod returns u modulo o.
func (u U18) Mod(o U18) U18 { return U18.cast(u % o) }

// And returns u&o reduced to 18 bits.
func (u U18) And[Int Integer](o Int) U18 { return U18.cast(u & U18(o)) }

// Or returns u|o reduced to 18 bits.
func (u U18) Or[Int Integer](o Int) U18 { return U18.cast(u | U18(o)) }

// Xor returns u^o reduced to 18 bits.
func (u U18) Xor[Int Integer](o Int) U18 { return U18.cast(u ^ U18(o)) }

// Shr returns u>>o reduced to 18 bits.
func (u U18) Shr[Int Integer](o Int) U18 { return U18.cast(u >> o) }

// Shl returns u<<o reduced to 18 bits.
func (u U18) Shl[Int Integer](o Int) U18 { return U18.cast(u << o) }

// Not returns bitwise complement of u reduced to 18 bits.
func (u U18) Not() U18 { return U18.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U18) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U18) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U18 value.
func (u U18) Signed() I18 { return I18.cast(I18(u)) }

// Clamp returns value saturated into the representable range of U18.
func (u U18) Clamp[Int Integer](value Int) U18 {
	return U18(min(uint64(max(value, 0)), 0x3ffff))
}

// Clip masks u to a bits-wide low field.
func (u U18) Clip(bits int) U18 {
	m := U18(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U18) Bit(index int) U18 {
	if index < 0 {
		index = 18 + index
	}
	return (u >> U18(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U18) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 18 + index
	}
	bit := U18(1) << U18(index)
	*u = U18.cast((*u &^ bit) | ((U18(v) & 1) << U18(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U18) Bits(lo, hi int) U18 {
	p := 18
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U18((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U18(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U18) SetBits[Int Integer](lo, hi int, v Int) {
	p := 18
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U18((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U18.cast((*u &^ mask) | ((U18(v) << U18(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U18) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 18 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U18) At(lo int, hi ...int) Range[U18] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 18 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 18 + last
		}
	}
	return Range[U18]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 14}
}

// Byte returns the byte at index idx.
func (u U18) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U18) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 18 + lo
	}
	mask := U18(uint64(0xff) << lo)
	*u = U18.cast((*u &^ mask) | ((U18(v) << uint(lo)) & mask))
}

// I18 is an 18-bit signed integer in two's complement.
type I18 int32

// AsI18 returns a I18 representing v reduced to 18 bits.
func AsI18[Int Integer](v Int) I18 { return I18.cast(I18(v)) }

func (I18) nbits() int           { return 18 }
func (I18) width() (w [18]uint8) { return }
func (i I18) cast() I18          { return i << 14 >> 14 }

// Set assigns v reduced to 18 bits to u.
func (i *I18) Set[Int Integer](v Int) I18 { *i = I18(v).cast(); return *i }

// Add returns i+o reduced to 18 bits.
func (i I18) Add[Int Integer](o Int) I18 { return I18.cast(i + I18(o)) }

// Sub returns i-o reduced to 18 bits.
func (i I18) Sub[Int Integer](o Int) I18 { return I18.cast(i - I18(o)) }

// Inc returns i+1 reduced to 18 bits.
func (i I18) Inc() I18 { return I18.cast(i + 1) }

// Dec returns i-1 reduced to 18 bits.
func (i I18) Dec() I18 { return I18.cast(i - 1) }

// Mul returns i*o reduced to 18 bits.
func (i I18) Mul[Int Integer](o Int) I18 { return I18.cast(i * I18(o)) }

// Div returns i divided by o.
func (i I18) Div(o I18) I18 { return I18.cast(i / o) }

// Mod returns i modulo o.
func (i I18) Mod(o I18) I18 { return I18.cast(i % o) }

// And returns i&o reduced to 18 bits.
func (i I18) And[Int Integer](o Int) I18 { return I18.cast(i & I18(o)) }

// Or returns i|o reduced to 18 bits.
func (i I18) Or[Int Integer](o Int) I18 { return I18.cast(i | I18(o)) }

// Xor returns i^o reduced to 18 bits.
func (i I18) Xor[Int Integer](o Int) I18 { return I18.cast(i ^ I18(o)) }

// Shr returns i>>o reduced to 18 bits.
func (i I18) Shr[Int Integer](o Int) I18 { return I18.cast(i >> o) }

// Shl returns i<<o reduced to 18 bits.
func (i I18) Shl[Int Integer](o Int) I18 { return I18.cast(i << o) }

// Not returns bitwise complement of i reduced to 18 bits.
func (i I18) Not() I18 { return I18.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I18) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I18) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U18 bit pattern.
func (i I18) Unsigned() U18 { return U18.cast(U18(i)) }

// Clamp returns value saturated into the representable range of I18.
func (i I18) Clamp[Int Integer](value Int) I18 {
	if value < 0 {
		return I18(max(int64(value), -131072))
	}
	return I18(min(uint64(value), 0x1ffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 18 bits.
func (i I18) Clip(bits int) I18 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I18(uint64(i)&m^b) - I18(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I18) Bit(index int) I18 {
	if index < 0 {
		index = 18 + index
	}
	return (i >> I18(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I18) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 18 + index
	}
	bit := I18(1) << I18(index)
	*i = I18.cast((*i &^ bit) | ((I18(v) & 1) << I18(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I18) Bits(lo, hi int) I18 {
	p := 18
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I18((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I18(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I18) SetBits[Int Integer](lo, hi int, v Int) {
	p := 18
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I18((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I18.cast((*i &^ mask) | ((I18(v) << I18(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I18) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 18 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I18) At(lo int, hi ...int) Range[I18] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 18 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 18 + last
		}
	}
	return Range[I18]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 14}
}

// Byte returns the byte at index idx.
func (i I18) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I18) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 18 + lo
	}
	mask := I18(uint64(0xff) << lo)
	*i = I18.cast((*i &^ mask) | ((I18(v) << uint(lo)) & mask))
}

// U19 is an 19-bit unsigned integer.
type U19 uint32

// AsU19 returns a U19 representing v reduced to 19 bits.
func AsU19[Int Integer](v Int) U19 { return U19.cast(U19(v)) }

func (U19) nbits() int           { return 19 }
func (U19) width() (w [19]uint8) { return }
func (u U19) mask() U19          { return 0x7ffff }
func (u U19) cast() U19          { return u & u.mask() }

// Set assigns v reduced to 19 bits to u.
func (u *U19) Set[Int Integer](v Int) U19 { *u = U19(v).cast(); return *u }

// Add returns u+o reduced to 19 bits.
func (u U19) Add[Int Integer](o Int) U19 { return U19.cast(u + U19(o)) }

// Sub returns u-o reduced to 19 bits.
func (u U19) Sub[Int Integer](o Int) U19 { return U19.cast(u - U19(o)) }

// Inc returns u+1 reduced to 19 bits.
func (u U19) Inc() U19 { return U19.cast(u + 1) }

// Dec returns u-1 reduced to 19 bits.
func (u U19) Dec() U19 { return U19.cast(u - 1) }

// Mul returns u*o reduced to 19 bits.
func (u U19) Mul[Int Integer](o Int) U19 { return U19.cast(u * U19(o)) }

// Div returns u divided by o.
func (u U19) Div(o U19) U19 { return U19.cast(u / o) }

// Mod returns u modulo o.
func (u U19) Mod(o U19) U19 { return U19.cast(u % o) }

// And returns u&o reduced to 19 bits.
func (u U19) And[Int Integer](o Int) U19 { return U19.cast(u & U19(o)) }

// Or returns u|o reduced to 19 bits.
func (u U19) Or[Int Integer](o Int) U19 { return U19.cast(u | U19(o)) }

// Xor returns u^o reduced to 19 bits.
func (u U19) Xor[Int Integer](o Int) U19 { return U19.cast(u ^ U19(o)) }

// Shr returns u>>o reduced to 19 bits.
func (u U19) Shr[Int Integer](o Int) U19 { return U19.cast(u >> o) }

// Shl returns u<<o reduced to 19 bits.
func (u U19) Shl[Int Integer](o Int) U19 { return U19.cast(u << o) }

// Not returns bitwise complement of u reduced to 19 bits.
func (u U19) Not() U19 { return U19.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U19) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U19) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U19 value.
func (u U19) Signed() I19 { return I19.cast(I19(u)) }

// Clamp returns value saturated into the representable range of U19.
func (u U19) Clamp[Int Integer](value Int) U19 {
	return U19(min(uint64(max(value, 0)), 0x7ffff))
}

// Clip masks u to a bits-wide low field.
func (u U19) Clip(bits int) U19 {
	m := U19(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U19) Bit(index int) U19 {
	if index < 0 {
		index = 19 + index
	}
	return (u >> U19(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U19) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 19 + index
	}
	bit := U19(1) << U19(index)
	*u = U19.cast((*u &^ bit) | ((U19(v) & 1) << U19(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U19) Bits(lo, hi int) U19 {
	p := 19
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U19((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U19(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U19) SetBits[Int Integer](lo, hi int, v Int) {
	p := 19
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U19((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U19.cast((*u &^ mask) | ((U19(v) << U19(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U19) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 19 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U19) At(lo int, hi ...int) Range[U19] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 19 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 19 + last
		}
	}
	return Range[U19]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 13}
}

// Byte returns the byte at index idx.
func (u U19) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U19) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 19 + lo
	}
	mask := U19(uint64(0xff) << lo)
	*u = U19.cast((*u &^ mask) | ((U19(v) << uint(lo)) & mask))
}

// I19 is an 19-bit signed integer in two's complement.
type I19 int32

// AsI19 returns a I19 representing v reduced to 19 bits.
func AsI19[Int Integer](v Int) I19 { return I19.cast(I19(v)) }

func (I19) nbits() int           { return 19 }
func (I19) width() (w [19]uint8) { return }
func (i I19) cast() I19          { return i << 13 >> 13 }

// Set assigns v reduced to 19 bits to u.
func (i *I19) Set[Int Integer](v Int) I19 { *i = I19(v).cast(); return *i }

// Add returns i+o reduced to 19 bits.
func (i I19) Add[Int Integer](o Int) I19 { return I19.cast(i + I19(o)) }

// Sub returns i-o reduced to 19 bits.
func (i I19) Sub[Int Integer](o Int) I19 { return I19.cast(i - I19(o)) }

// Inc returns i+1 reduced to 19 bits.
func (i I19) Inc() I19 { return I19.cast(i + 1) }

// Dec returns i-1 reduced to 19 bits.
func (i I19) Dec() I19 { return I19.cast(i - 1) }

// Mul returns i*o reduced to 19 bits.
func (i I19) Mul[Int Integer](o Int) I19 { return I19.cast(i * I19(o)) }

// Div returns i divided by o.
func (i I19) Div(o I19) I19 { return I19.cast(i / o) }

// Mod returns i modulo o.
func (i I19) Mod(o I19) I19 { return I19.cast(i % o) }

// And returns i&o reduced to 19 bits.
func (i I19) And[Int Integer](o Int) I19 { return I19.cast(i & I19(o)) }

// Or returns i|o reduced to 19 bits.
func (i I19) Or[Int Integer](o Int) I19 { return I19.cast(i | I19(o)) }

// Xor returns i^o reduced to 19 bits.
func (i I19) Xor[Int Integer](o Int) I19 { return I19.cast(i ^ I19(o)) }

// Shr returns i>>o reduced to 19 bits.
func (i I19) Shr[Int Integer](o Int) I19 { return I19.cast(i >> o) }

// Shl returns i<<o reduced to 19 bits.
func (i I19) Shl[Int Integer](o Int) I19 { return I19.cast(i << o) }

// Not returns bitwise complement of i reduced to 19 bits.
func (i I19) Not() I19 { return I19.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I19) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I19) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U19 bit pattern.
func (i I19) Unsigned() U19 { return U19.cast(U19(i)) }

// Clamp returns value saturated into the representable range of I19.
func (i I19) Clamp[Int Integer](value Int) I19 {
	if value < 0 {
		return I19(max(int64(value), -262144))
	}
	return I19(min(uint64(value), 0x3ffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 19 bits.
func (i I19) Clip(bits int) I19 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I19(uint64(i)&m^b) - I19(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I19) Bit(index int) I19 {
	if index < 0 {
		index = 19 + index
	}
	return (i >> I19(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I19) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 19 + index
	}
	bit := I19(1) << I19(index)
	*i = I19.cast((*i &^ bit) | ((I19(v) & 1) << I19(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I19) Bits(lo, hi int) I19 {
	p := 19
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I19((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I19(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I19) SetBits[Int Integer](lo, hi int, v Int) {
	p := 19
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I19((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I19.cast((*i &^ mask) | ((I19(v) << I19(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I19) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 19 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I19) At(lo int, hi ...int) Range[I19] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 19 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 19 + last
		}
	}
	return Range[I19]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 13}
}

// Byte returns the byte at index idx.
func (i I19) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I19) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 19 + lo
	}
	mask := I19(uint64(0xff) << lo)
	*i = I19.cast((*i &^ mask) | ((I19(v) << uint(lo)) & mask))
}

// U20 is an 20-bit unsigned integer.
type U20 uint32

// AsU20 returns a U20 representing v reduced to 20 bits.
func AsU20[Int Integer](v Int) U20 { return U20.cast(U20(v)) }

func (U20) nbits() int           { return 20 }
func (U20) width() (w [20]uint8) { return }
func (u U20) mask() U20          { return 0xfffff }
func (u U20) cast() U20          { return u & u.mask() }

// Set assigns v reduced to 20 bits to u.
func (u *U20) Set[Int Integer](v Int) U20 { *u = U20(v).cast(); return *u }

// Add returns u+o reduced to 20 bits.
func (u U20) Add[Int Integer](o Int) U20 { return U20.cast(u + U20(o)) }

// Sub returns u-o reduced to 20 bits.
func (u U20) Sub[Int Integer](o Int) U20 { return U20.cast(u - U20(o)) }

// Inc returns u+1 reduced to 20 bits.
func (u U20) Inc() U20 { return U20.cast(u + 1) }

// Dec returns u-1 reduced to 20 bits.
func (u U20) Dec() U20 { return U20.cast(u - 1) }

// Mul returns u*o reduced to 20 bits.
func (u U20) Mul[Int Integer](o Int) U20 { return U20.cast(u * U20(o)) }

// Div returns u divided by o.
func (u U20) Div(o U20) U20 { return U20.cast(u / o) }

// Mod returns u modulo o.
func (u U20) Mod(o U20) U20 { return U20.cast(u % o) }

// And returns u&o reduced to 20 bits.
func (u U20) And[Int Integer](o Int) U20 { return U20.cast(u & U20(o)) }

// Or returns u|o reduced to 20 bits.
func (u U20) Or[Int Integer](o Int) U20 { return U20.cast(u | U20(o)) }

// Xor returns u^o reduced to 20 bits.
func (u U20) Xor[Int Integer](o Int) U20 { return U20.cast(u ^ U20(o)) }

// Shr returns u>>o reduced to 20 bits.
func (u U20) Shr[Int Integer](o Int) U20 { return U20.cast(u >> o) }

// Shl returns u<<o reduced to 20 bits.
func (u U20) Shl[Int Integer](o Int) U20 { return U20.cast(u << o) }

// Not returns bitwise complement of u reduced to 20 bits.
func (u U20) Not() U20 { return U20.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U20) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U20) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U20 value.
func (u U20) Signed() I20 { return I20.cast(I20(u)) }

// Clamp returns value saturated into the representable range of U20.
func (u U20) Clamp[Int Integer](value Int) U20 {
	return U20(min(uint64(max(value, 0)), 0xfffff))
}

// Clip masks u to a bits-wide low field.
func (u U20) Clip(bits int) U20 {
	m := U20(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U20) Bit(index int) U20 {
	if index < 0 {
		index = 20 + index
	}
	return (u >> U20(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U20) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 20 + index
	}
	bit := U20(1) << U20(index)
	*u = U20.cast((*u &^ bit) | ((U20(v) & 1) << U20(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U20) Bits(lo, hi int) U20 {
	p := 20
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U20((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U20(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U20) SetBits[Int Integer](lo, hi int, v Int) {
	p := 20
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U20((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U20.cast((*u &^ mask) | ((U20(v) << U20(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U20) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 20 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U20) At(lo int, hi ...int) Range[U20] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 20 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 20 + last
		}
	}
	return Range[U20]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 12}
}

// Byte returns the byte at index idx.
func (u U20) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U20) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 20 + lo
	}
	mask := U20(uint64(0xff) << lo)
	*u = U20.cast((*u &^ mask) | ((U20(v) << uint(lo)) & mask))
}

// I20 is an 20-bit signed integer in two's complement.
type I20 int32

// AsI20 returns a I20 representing v reduced to 20 bits.
func AsI20[Int Integer](v Int) I20 { return I20.cast(I20(v)) }

func (I20) nbits() int           { return 20 }
func (I20) width() (w [20]uint8) { return }
func (i I20) cast() I20          { return i << 12 >> 12 }

// Set assigns v reduced to 20 bits to u.
func (i *I20) Set[Int Integer](v Int) I20 { *i = I20(v).cast(); return *i }

// Add returns i+o reduced to 20 bits.
func (i I20) Add[Int Integer](o Int) I20 { return I20.cast(i + I20(o)) }

// Sub returns i-o reduced to 20 bits.
func (i I20) Sub[Int Integer](o Int) I20 { return I20.cast(i - I20(o)) }

// Inc returns i+1 reduced to 20 bits.
func (i I20) Inc() I20 { return I20.cast(i + 1) }

// Dec returns i-1 reduced to 20 bits.
func (i I20) Dec() I20 { return I20.cast(i - 1) }

// Mul returns i*o reduced to 20 bits.
func (i I20) Mul[Int Integer](o Int) I20 { return I20.cast(i * I20(o)) }

// Div returns i divided by o.
func (i I20) Div(o I20) I20 { return I20.cast(i / o) }

// Mod returns i modulo o.
func (i I20) Mod(o I20) I20 { return I20.cast(i % o) }

// And returns i&o reduced to 20 bits.
func (i I20) And[Int Integer](o Int) I20 { return I20.cast(i & I20(o)) }

// Or returns i|o reduced to 20 bits.
func (i I20) Or[Int Integer](o Int) I20 { return I20.cast(i | I20(o)) }

// Xor returns i^o reduced to 20 bits.
func (i I20) Xor[Int Integer](o Int) I20 { return I20.cast(i ^ I20(o)) }

// Shr returns i>>o reduced to 20 bits.
func (i I20) Shr[Int Integer](o Int) I20 { return I20.cast(i >> o) }

// Shl returns i<<o reduced to 20 bits.
func (i I20) Shl[Int Integer](o Int) I20 { return I20.cast(i << o) }

// Not returns bitwise complement of i reduced to 20 bits.
func (i I20) Not() I20 { return I20.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I20) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I20) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U20 bit pattern.
func (i I20) Unsigned() U20 { return U20.cast(U20(i)) }

// Clamp returns value saturated into the representable range of I20.
func (i I20) Clamp[Int Integer](value Int) I20 {
	if value < 0 {
		return I20(max(int64(value), -524288))
	}
	return I20(min(uint64(value), 0x7ffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 20 bits.
func (i I20) Clip(bits int) I20 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I20(uint64(i)&m^b) - I20(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I20) Bit(index int) I20 {
	if index < 0 {
		index = 20 + index
	}
	return (i >> I20(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I20) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 20 + index
	}
	bit := I20(1) << I20(index)
	*i = I20.cast((*i &^ bit) | ((I20(v) & 1) << I20(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I20) Bits(lo, hi int) I20 {
	p := 20
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I20((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I20(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I20) SetBits[Int Integer](lo, hi int, v Int) {
	p := 20
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I20((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I20.cast((*i &^ mask) | ((I20(v) << I20(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I20) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 20 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I20) At(lo int, hi ...int) Range[I20] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 20 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 20 + last
		}
	}
	return Range[I20]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 12}
}

// Byte returns the byte at index idx.
func (i I20) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I20) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 20 + lo
	}
	mask := I20(uint64(0xff) << lo)
	*i = I20.cast((*i &^ mask) | ((I20(v) << uint(lo)) & mask))
}

// U21 is an 21-bit unsigned integer.
type U21 uint32

// AsU21 returns a U21 representing v reduced to 21 bits.
func AsU21[Int Integer](v Int) U21 { return U21.cast(U21(v)) }

func (U21) nbits() int           { return 21 }
func (U21) width() (w [21]uint8) { return }
func (u U21) mask() U21          { return 0x1fffff }
func (u U21) cast() U21          { return u & u.mask() }

// Set assigns v reduced to 21 bits to u.
func (u *U21) Set[Int Integer](v Int) U21 { *u = U21(v).cast(); return *u }

// Add returns u+o reduced to 21 bits.
func (u U21) Add[Int Integer](o Int) U21 { return U21.cast(u + U21(o)) }

// Sub returns u-o reduced to 21 bits.
func (u U21) Sub[Int Integer](o Int) U21 { return U21.cast(u - U21(o)) }

// Inc returns u+1 reduced to 21 bits.
func (u U21) Inc() U21 { return U21.cast(u + 1) }

// Dec returns u-1 reduced to 21 bits.
func (u U21) Dec() U21 { return U21.cast(u - 1) }

// Mul returns u*o reduced to 21 bits.
func (u U21) Mul[Int Integer](o Int) U21 { return U21.cast(u * U21(o)) }

// Div returns u divided by o.
func (u U21) Div(o U21) U21 { return U21.cast(u / o) }

// Mod returns u modulo o.
func (u U21) Mod(o U21) U21 { return U21.cast(u % o) }

// And returns u&o reduced to 21 bits.
func (u U21) And[Int Integer](o Int) U21 { return U21.cast(u & U21(o)) }

// Or returns u|o reduced to 21 bits.
func (u U21) Or[Int Integer](o Int) U21 { return U21.cast(u | U21(o)) }

// Xor returns u^o reduced to 21 bits.
func (u U21) Xor[Int Integer](o Int) U21 { return U21.cast(u ^ U21(o)) }

// Shr returns u>>o reduced to 21 bits.
func (u U21) Shr[Int Integer](o Int) U21 { return U21.cast(u >> o) }

// Shl returns u<<o reduced to 21 bits.
func (u U21) Shl[Int Integer](o Int) U21 { return U21.cast(u << o) }

// Not returns bitwise complement of u reduced to 21 bits.
func (u U21) Not() U21 { return U21.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U21) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U21) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U21 value.
func (u U21) Signed() I21 { return I21.cast(I21(u)) }

// Clamp returns value saturated into the representable range of U21.
func (u U21) Clamp[Int Integer](value Int) U21 {
	return U21(min(uint64(max(value, 0)), 0x1fffff))
}

// Clip masks u to a bits-wide low field.
func (u U21) Clip(bits int) U21 {
	m := U21(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U21) Bit(index int) U21 {
	if index < 0 {
		index = 21 + index
	}
	return (u >> U21(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U21) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 21 + index
	}
	bit := U21(1) << U21(index)
	*u = U21.cast((*u &^ bit) | ((U21(v) & 1) << U21(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U21) Bits(lo, hi int) U21 {
	p := 21
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U21((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U21(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U21) SetBits[Int Integer](lo, hi int, v Int) {
	p := 21
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U21((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U21.cast((*u &^ mask) | ((U21(v) << U21(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U21) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 21 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U21) At(lo int, hi ...int) Range[U21] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 21 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 21 + last
		}
	}
	return Range[U21]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 11}
}

// Byte returns the byte at index idx.
func (u U21) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U21) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 21 + lo
	}
	mask := U21(uint64(0xff) << lo)
	*u = U21.cast((*u &^ mask) | ((U21(v) << uint(lo)) & mask))
}

// I21 is an 21-bit signed integer in two's complement.
type I21 int32

// AsI21 returns a I21 representing v reduced to 21 bits.
func AsI21[Int Integer](v Int) I21 { return I21.cast(I21(v)) }

func (I21) nbits() int           { return 21 }
func (I21) width() (w [21]uint8) { return }
func (i I21) cast() I21          { return i << 11 >> 11 }

// Set assigns v reduced to 21 bits to u.
func (i *I21) Set[Int Integer](v Int) I21 { *i = I21(v).cast(); return *i }

// Add returns i+o reduced to 21 bits.
func (i I21) Add[Int Integer](o Int) I21 { return I21.cast(i + I21(o)) }

// Sub returns i-o reduced to 21 bits.
func (i I21) Sub[Int Integer](o Int) I21 { return I21.cast(i - I21(o)) }

// Inc returns i+1 reduced to 21 bits.
func (i I21) Inc() I21 { return I21.cast(i + 1) }

// Dec returns i-1 reduced to 21 bits.
func (i I21) Dec() I21 { return I21.cast(i - 1) }

// Mul returns i*o reduced to 21 bits.
func (i I21) Mul[Int Integer](o Int) I21 { return I21.cast(i * I21(o)) }

// Div returns i divided by o.
func (i I21) Div(o I21) I21 { return I21.cast(i / o) }

// Mod returns i modulo o.
func (i I21) Mod(o I21) I21 { return I21.cast(i % o) }

// And returns i&o reduced to 21 bits.
func (i I21) And[Int Integer](o Int) I21 { return I21.cast(i & I21(o)) }

// Or returns i|o reduced to 21 bits.
func (i I21) Or[Int Integer](o Int) I21 { return I21.cast(i | I21(o)) }

// Xor returns i^o reduced to 21 bits.
func (i I21) Xor[Int Integer](o Int) I21 { return I21.cast(i ^ I21(o)) }

// Shr returns i>>o reduced to 21 bits.
func (i I21) Shr[Int Integer](o Int) I21 { return I21.cast(i >> o) }

// Shl returns i<<o reduced to 21 bits.
func (i I21) Shl[Int Integer](o Int) I21 { return I21.cast(i << o) }

// Not returns bitwise complement of i reduced to 21 bits.
func (i I21) Not() I21 { return I21.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I21) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I21) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U21 bit pattern.
func (i I21) Unsigned() U21 { return U21.cast(U21(i)) }

// Clamp returns value saturated into the representable range of I21.
func (i I21) Clamp[Int Integer](value Int) I21 {
	if value < 0 {
		return I21(max(int64(value), -1048576))
	}
	return I21(min(uint64(value), 0xfffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 21 bits.
func (i I21) Clip(bits int) I21 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I21(uint64(i)&m^b) - I21(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I21) Bit(index int) I21 {
	if index < 0 {
		index = 21 + index
	}
	return (i >> I21(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I21) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 21 + index
	}
	bit := I21(1) << I21(index)
	*i = I21.cast((*i &^ bit) | ((I21(v) & 1) << I21(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I21) Bits(lo, hi int) I21 {
	p := 21
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I21((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I21(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I21) SetBits[Int Integer](lo, hi int, v Int) {
	p := 21
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I21((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I21.cast((*i &^ mask) | ((I21(v) << I21(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I21) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 21 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I21) At(lo int, hi ...int) Range[I21] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 21 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 21 + last
		}
	}
	return Range[I21]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 11}
}

// Byte returns the byte at index idx.
func (i I21) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I21) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 21 + lo
	}
	mask := I21(uint64(0xff) << lo)
	*i = I21.cast((*i &^ mask) | ((I21(v) << uint(lo)) & mask))
}

// U22 is an 22-bit unsigned integer.
type U22 uint32

// AsU22 returns a U22 representing v reduced to 22 bits.
func AsU22[Int Integer](v Int) U22 { return U22.cast(U22(v)) }

func (U22) nbits() int           { return 22 }
func (U22) width() (w [22]uint8) { return }
func (u U22) mask() U22          { return 0x3fffff }
func (u U22) cast() U22          { return u & u.mask() }

// Set assigns v reduced to 22 bits to u.
func (u *U22) Set[Int Integer](v Int) U22 { *u = U22(v).cast(); return *u }

// Add returns u+o reduced to 22 bits.
func (u U22) Add[Int Integer](o Int) U22 { return U22.cast(u + U22(o)) }

// Sub returns u-o reduced to 22 bits.
func (u U22) Sub[Int Integer](o Int) U22 { return U22.cast(u - U22(o)) }

// Inc returns u+1 reduced to 22 bits.
func (u U22) Inc() U22 { return U22.cast(u + 1) }

// Dec returns u-1 reduced to 22 bits.
func (u U22) Dec() U22 { return U22.cast(u - 1) }

// Mul returns u*o reduced to 22 bits.
func (u U22) Mul[Int Integer](o Int) U22 { return U22.cast(u * U22(o)) }

// Div returns u divided by o.
func (u U22) Div(o U22) U22 { return U22.cast(u / o) }

// Mod returns u modulo o.
func (u U22) Mod(o U22) U22 { return U22.cast(u % o) }

// And returns u&o reduced to 22 bits.
func (u U22) And[Int Integer](o Int) U22 { return U22.cast(u & U22(o)) }

// Or returns u|o reduced to 22 bits.
func (u U22) Or[Int Integer](o Int) U22 { return U22.cast(u | U22(o)) }

// Xor returns u^o reduced to 22 bits.
func (u U22) Xor[Int Integer](o Int) U22 { return U22.cast(u ^ U22(o)) }

// Shr returns u>>o reduced to 22 bits.
func (u U22) Shr[Int Integer](o Int) U22 { return U22.cast(u >> o) }

// Shl returns u<<o reduced to 22 bits.
func (u U22) Shl[Int Integer](o Int) U22 { return U22.cast(u << o) }

// Not returns bitwise complement of u reduced to 22 bits.
func (u U22) Not() U22 { return U22.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U22) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U22) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U22 value.
func (u U22) Signed() I22 { return I22.cast(I22(u)) }

// Clamp returns value saturated into the representable range of U22.
func (u U22) Clamp[Int Integer](value Int) U22 {
	return U22(min(uint64(max(value, 0)), 0x3fffff))
}

// Clip masks u to a bits-wide low field.
func (u U22) Clip(bits int) U22 {
	m := U22(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U22) Bit(index int) U22 {
	if index < 0 {
		index = 22 + index
	}
	return (u >> U22(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U22) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 22 + index
	}
	bit := U22(1) << U22(index)
	*u = U22.cast((*u &^ bit) | ((U22(v) & 1) << U22(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U22) Bits(lo, hi int) U22 {
	p := 22
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U22((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U22(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U22) SetBits[Int Integer](lo, hi int, v Int) {
	p := 22
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U22((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U22.cast((*u &^ mask) | ((U22(v) << U22(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U22) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 22 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U22) At(lo int, hi ...int) Range[U22] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 22 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 22 + last
		}
	}
	return Range[U22]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 10}
}

// Byte returns the byte at index idx.
func (u U22) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U22) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 22 + lo
	}
	mask := U22(uint64(0xff) << lo)
	*u = U22.cast((*u &^ mask) | ((U22(v) << uint(lo)) & mask))
}

// I22 is an 22-bit signed integer in two's complement.
type I22 int32

// AsI22 returns a I22 representing v reduced to 22 bits.
func AsI22[Int Integer](v Int) I22 { return I22.cast(I22(v)) }

func (I22) nbits() int           { return 22 }
func (I22) width() (w [22]uint8) { return }
func (i I22) cast() I22          { return i << 10 >> 10 }

// Set assigns v reduced to 22 bits to u.
func (i *I22) Set[Int Integer](v Int) I22 { *i = I22(v).cast(); return *i }

// Add returns i+o reduced to 22 bits.
func (i I22) Add[Int Integer](o Int) I22 { return I22.cast(i + I22(o)) }

// Sub returns i-o reduced to 22 bits.
func (i I22) Sub[Int Integer](o Int) I22 { return I22.cast(i - I22(o)) }

// Inc returns i+1 reduced to 22 bits.
func (i I22) Inc() I22 { return I22.cast(i + 1) }

// Dec returns i-1 reduced to 22 bits.
func (i I22) Dec() I22 { return I22.cast(i - 1) }

// Mul returns i*o reduced to 22 bits.
func (i I22) Mul[Int Integer](o Int) I22 { return I22.cast(i * I22(o)) }

// Div returns i divided by o.
func (i I22) Div(o I22) I22 { return I22.cast(i / o) }

// Mod returns i modulo o.
func (i I22) Mod(o I22) I22 { return I22.cast(i % o) }

// And returns i&o reduced to 22 bits.
func (i I22) And[Int Integer](o Int) I22 { return I22.cast(i & I22(o)) }

// Or returns i|o reduced to 22 bits.
func (i I22) Or[Int Integer](o Int) I22 { return I22.cast(i | I22(o)) }

// Xor returns i^o reduced to 22 bits.
func (i I22) Xor[Int Integer](o Int) I22 { return I22.cast(i ^ I22(o)) }

// Shr returns i>>o reduced to 22 bits.
func (i I22) Shr[Int Integer](o Int) I22 { return I22.cast(i >> o) }

// Shl returns i<<o reduced to 22 bits.
func (i I22) Shl[Int Integer](o Int) I22 { return I22.cast(i << o) }

// Not returns bitwise complement of i reduced to 22 bits.
func (i I22) Not() I22 { return I22.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I22) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I22) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U22 bit pattern.
func (i I22) Unsigned() U22 { return U22.cast(U22(i)) }

// Clamp returns value saturated into the representable range of I22.
func (i I22) Clamp[Int Integer](value Int) I22 {
	if value < 0 {
		return I22(max(int64(value), -2097152))
	}
	return I22(min(uint64(value), 0x1fffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 22 bits.
func (i I22) Clip(bits int) I22 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I22(uint64(i)&m^b) - I22(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I22) Bit(index int) I22 {
	if index < 0 {
		index = 22 + index
	}
	return (i >> I22(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I22) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 22 + index
	}
	bit := I22(1) << I22(index)
	*i = I22.cast((*i &^ bit) | ((I22(v) & 1) << I22(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I22) Bits(lo, hi int) I22 {
	p := 22
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I22((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I22(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I22) SetBits[Int Integer](lo, hi int, v Int) {
	p := 22
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I22((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I22.cast((*i &^ mask) | ((I22(v) << I22(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I22) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 22 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I22) At(lo int, hi ...int) Range[I22] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 22 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 22 + last
		}
	}
	return Range[I22]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 10}
}

// Byte returns the byte at index idx.
func (i I22) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I22) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 22 + lo
	}
	mask := I22(uint64(0xff) << lo)
	*i = I22.cast((*i &^ mask) | ((I22(v) << uint(lo)) & mask))
}

// U23 is an 23-bit unsigned integer.
type U23 uint32

// AsU23 returns a U23 representing v reduced to 23 bits.
func AsU23[Int Integer](v Int) U23 { return U23.cast(U23(v)) }

func (U23) nbits() int           { return 23 }
func (U23) width() (w [23]uint8) { return }
func (u U23) mask() U23          { return 0x7fffff }
func (u U23) cast() U23          { return u & u.mask() }

// Set assigns v reduced to 23 bits to u.
func (u *U23) Set[Int Integer](v Int) U23 { *u = U23(v).cast(); return *u }

// Add returns u+o reduced to 23 bits.
func (u U23) Add[Int Integer](o Int) U23 { return U23.cast(u + U23(o)) }

// Sub returns u-o reduced to 23 bits.
func (u U23) Sub[Int Integer](o Int) U23 { return U23.cast(u - U23(o)) }

// Inc returns u+1 reduced to 23 bits.
func (u U23) Inc() U23 { return U23.cast(u + 1) }

// Dec returns u-1 reduced to 23 bits.
func (u U23) Dec() U23 { return U23.cast(u - 1) }

// Mul returns u*o reduced to 23 bits.
func (u U23) Mul[Int Integer](o Int) U23 { return U23.cast(u * U23(o)) }

// Div returns u divided by o.
func (u U23) Div(o U23) U23 { return U23.cast(u / o) }

// Mod returns u modulo o.
func (u U23) Mod(o U23) U23 { return U23.cast(u % o) }

// And returns u&o reduced to 23 bits.
func (u U23) And[Int Integer](o Int) U23 { return U23.cast(u & U23(o)) }

// Or returns u|o reduced to 23 bits.
func (u U23) Or[Int Integer](o Int) U23 { return U23.cast(u | U23(o)) }

// Xor returns u^o reduced to 23 bits.
func (u U23) Xor[Int Integer](o Int) U23 { return U23.cast(u ^ U23(o)) }

// Shr returns u>>o reduced to 23 bits.
func (u U23) Shr[Int Integer](o Int) U23 { return U23.cast(u >> o) }

// Shl returns u<<o reduced to 23 bits.
func (u U23) Shl[Int Integer](o Int) U23 { return U23.cast(u << o) }

// Not returns bitwise complement of u reduced to 23 bits.
func (u U23) Not() U23 { return U23.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U23) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U23) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U23 value.
func (u U23) Signed() I23 { return I23.cast(I23(u)) }

// Clamp returns value saturated into the representable range of U23.
func (u U23) Clamp[Int Integer](value Int) U23 {
	return U23(min(uint64(max(value, 0)), 0x7fffff))
}

// Clip masks u to a bits-wide low field.
func (u U23) Clip(bits int) U23 {
	m := U23(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U23) Bit(index int) U23 {
	if index < 0 {
		index = 23 + index
	}
	return (u >> U23(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U23) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 23 + index
	}
	bit := U23(1) << U23(index)
	*u = U23.cast((*u &^ bit) | ((U23(v) & 1) << U23(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U23) Bits(lo, hi int) U23 {
	p := 23
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U23((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U23(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U23) SetBits[Int Integer](lo, hi int, v Int) {
	p := 23
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U23((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U23.cast((*u &^ mask) | ((U23(v) << U23(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U23) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 23 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U23) At(lo int, hi ...int) Range[U23] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 23 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 23 + last
		}
	}
	return Range[U23]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 9}
}

// Byte returns the byte at index idx.
func (u U23) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U23) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 23 + lo
	}
	mask := U23(uint64(0xff) << lo)
	*u = U23.cast((*u &^ mask) | ((U23(v) << uint(lo)) & mask))
}

// I23 is an 23-bit signed integer in two's complement.
type I23 int32

// AsI23 returns a I23 representing v reduced to 23 bits.
func AsI23[Int Integer](v Int) I23 { return I23.cast(I23(v)) }

func (I23) nbits() int           { return 23 }
func (I23) width() (w [23]uint8) { return }
func (i I23) cast() I23          { return i << 9 >> 9 }

// Set assigns v reduced to 23 bits to u.
func (i *I23) Set[Int Integer](v Int) I23 { *i = I23(v).cast(); return *i }

// Add returns i+o reduced to 23 bits.
func (i I23) Add[Int Integer](o Int) I23 { return I23.cast(i + I23(o)) }

// Sub returns i-o reduced to 23 bits.
func (i I23) Sub[Int Integer](o Int) I23 { return I23.cast(i - I23(o)) }

// Inc returns i+1 reduced to 23 bits.
func (i I23) Inc() I23 { return I23.cast(i + 1) }

// Dec returns i-1 reduced to 23 bits.
func (i I23) Dec() I23 { return I23.cast(i - 1) }

// Mul returns i*o reduced to 23 bits.
func (i I23) Mul[Int Integer](o Int) I23 { return I23.cast(i * I23(o)) }

// Div returns i divided by o.
func (i I23) Div(o I23) I23 { return I23.cast(i / o) }

// Mod returns i modulo o.
func (i I23) Mod(o I23) I23 { return I23.cast(i % o) }

// And returns i&o reduced to 23 bits.
func (i I23) And[Int Integer](o Int) I23 { return I23.cast(i & I23(o)) }

// Or returns i|o reduced to 23 bits.
func (i I23) Or[Int Integer](o Int) I23 { return I23.cast(i | I23(o)) }

// Xor returns i^o reduced to 23 bits.
func (i I23) Xor[Int Integer](o Int) I23 { return I23.cast(i ^ I23(o)) }

// Shr returns i>>o reduced to 23 bits.
func (i I23) Shr[Int Integer](o Int) I23 { return I23.cast(i >> o) }

// Shl returns i<<o reduced to 23 bits.
func (i I23) Shl[Int Integer](o Int) I23 { return I23.cast(i << o) }

// Not returns bitwise complement of i reduced to 23 bits.
func (i I23) Not() I23 { return I23.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I23) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I23) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U23 bit pattern.
func (i I23) Unsigned() U23 { return U23.cast(U23(i)) }

// Clamp returns value saturated into the representable range of I23.
func (i I23) Clamp[Int Integer](value Int) I23 {
	if value < 0 {
		return I23(max(int64(value), -4194304))
	}
	return I23(min(uint64(value), 0x3fffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 23 bits.
func (i I23) Clip(bits int) I23 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I23(uint64(i)&m^b) - I23(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I23) Bit(index int) I23 {
	if index < 0 {
		index = 23 + index
	}
	return (i >> I23(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I23) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 23 + index
	}
	bit := I23(1) << I23(index)
	*i = I23.cast((*i &^ bit) | ((I23(v) & 1) << I23(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I23) Bits(lo, hi int) I23 {
	p := 23
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I23((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I23(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I23) SetBits[Int Integer](lo, hi int, v Int) {
	p := 23
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I23((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I23.cast((*i &^ mask) | ((I23(v) << I23(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I23) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 23 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I23) At(lo int, hi ...int) Range[I23] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 23 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 23 + last
		}
	}
	return Range[I23]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 9}
}

// Byte returns the byte at index idx.
func (i I23) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I23) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 23 + lo
	}
	mask := I23(uint64(0xff) << lo)
	*i = I23.cast((*i &^ mask) | ((I23(v) << uint(lo)) & mask))
}

// U24 is an 24-bit unsigned integer.
type U24 uint32

// AsU24 returns a U24 representing v reduced to 24 bits.
func AsU24[Int Integer](v Int) U24 { return U24.cast(U24(v)) }

func (U24) nbits() int           { return 24 }
func (U24) width() (w [24]uint8) { return }
func (u U24) mask() U24          { return 0xffffff }
func (u U24) cast() U24          { return u & u.mask() }

// Set assigns v reduced to 24 bits to u.
func (u *U24) Set[Int Integer](v Int) U24 { *u = U24(v).cast(); return *u }

// Add returns u+o reduced to 24 bits.
func (u U24) Add[Int Integer](o Int) U24 { return U24.cast(u + U24(o)) }

// Sub returns u-o reduced to 24 bits.
func (u U24) Sub[Int Integer](o Int) U24 { return U24.cast(u - U24(o)) }

// Inc returns u+1 reduced to 24 bits.
func (u U24) Inc() U24 { return U24.cast(u + 1) }

// Dec returns u-1 reduced to 24 bits.
func (u U24) Dec() U24 { return U24.cast(u - 1) }

// Mul returns u*o reduced to 24 bits.
func (u U24) Mul[Int Integer](o Int) U24 { return U24.cast(u * U24(o)) }

// Div returns u divided by o.
func (u U24) Div(o U24) U24 { return U24.cast(u / o) }

// Mod returns u modulo o.
func (u U24) Mod(o U24) U24 { return U24.cast(u % o) }

// And returns u&o reduced to 24 bits.
func (u U24) And[Int Integer](o Int) U24 { return U24.cast(u & U24(o)) }

// Or returns u|o reduced to 24 bits.
func (u U24) Or[Int Integer](o Int) U24 { return U24.cast(u | U24(o)) }

// Xor returns u^o reduced to 24 bits.
func (u U24) Xor[Int Integer](o Int) U24 { return U24.cast(u ^ U24(o)) }

// Shr returns u>>o reduced to 24 bits.
func (u U24) Shr[Int Integer](o Int) U24 { return U24.cast(u >> o) }

// Shl returns u<<o reduced to 24 bits.
func (u U24) Shl[Int Integer](o Int) U24 { return U24.cast(u << o) }

// Not returns bitwise complement of u reduced to 24 bits.
func (u U24) Not() U24 { return U24.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U24) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U24) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U24 value.
func (u U24) Signed() I24 { return I24.cast(I24(u)) }

// Clamp returns value saturated into the representable range of U24.
func (u U24) Clamp[Int Integer](value Int) U24 {
	return U24(min(uint64(max(value, 0)), 0xffffff))
}

// Clip masks u to a bits-wide low field.
func (u U24) Clip(bits int) U24 {
	m := U24(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U24) Bit(index int) U24 {
	if index < 0 {
		index = 24 + index
	}
	return (u >> U24(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U24) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 24 + index
	}
	bit := U24(1) << U24(index)
	*u = U24.cast((*u &^ bit) | ((U24(v) & 1) << U24(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U24) Bits(lo, hi int) U24 {
	p := 24
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U24((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U24(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U24) SetBits[Int Integer](lo, hi int, v Int) {
	p := 24
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U24((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U24.cast((*u &^ mask) | ((U24(v) << U24(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U24) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 24 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U24) At(lo int, hi ...int) Range[U24] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 24 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 24 + last
		}
	}
	return Range[U24]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 8}
}

// Byte returns the byte at index idx.
func (u U24) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U24) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 24 + lo
	}
	mask := U24(uint64(0xff) << lo)
	*u = U24.cast((*u &^ mask) | ((U24(v) << uint(lo)) & mask))
}

// I24 is an 24-bit signed integer in two's complement.
type I24 int32

// AsI24 returns a I24 representing v reduced to 24 bits.
func AsI24[Int Integer](v Int) I24 { return I24.cast(I24(v)) }

func (I24) nbits() int           { return 24 }
func (I24) width() (w [24]uint8) { return }
func (i I24) cast() I24          { return i << 8 >> 8 }

// Set assigns v reduced to 24 bits to u.
func (i *I24) Set[Int Integer](v Int) I24 { *i = I24(v).cast(); return *i }

// Add returns i+o reduced to 24 bits.
func (i I24) Add[Int Integer](o Int) I24 { return I24.cast(i + I24(o)) }

// Sub returns i-o reduced to 24 bits.
func (i I24) Sub[Int Integer](o Int) I24 { return I24.cast(i - I24(o)) }

// Inc returns i+1 reduced to 24 bits.
func (i I24) Inc() I24 { return I24.cast(i + 1) }

// Dec returns i-1 reduced to 24 bits.
func (i I24) Dec() I24 { return I24.cast(i - 1) }

// Mul returns i*o reduced to 24 bits.
func (i I24) Mul[Int Integer](o Int) I24 { return I24.cast(i * I24(o)) }

// Div returns i divided by o.
func (i I24) Div(o I24) I24 { return I24.cast(i / o) }

// Mod returns i modulo o.
func (i I24) Mod(o I24) I24 { return I24.cast(i % o) }

// And returns i&o reduced to 24 bits.
func (i I24) And[Int Integer](o Int) I24 { return I24.cast(i & I24(o)) }

// Or returns i|o reduced to 24 bits.
func (i I24) Or[Int Integer](o Int) I24 { return I24.cast(i | I24(o)) }

// Xor returns i^o reduced to 24 bits.
func (i I24) Xor[Int Integer](o Int) I24 { return I24.cast(i ^ I24(o)) }

// Shr returns i>>o reduced to 24 bits.
func (i I24) Shr[Int Integer](o Int) I24 { return I24.cast(i >> o) }

// Shl returns i<<o reduced to 24 bits.
func (i I24) Shl[Int Integer](o Int) I24 { return I24.cast(i << o) }

// Not returns bitwise complement of i reduced to 24 bits.
func (i I24) Not() I24 { return I24.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I24) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I24) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U24 bit pattern.
func (i I24) Unsigned() U24 { return U24.cast(U24(i)) }

// Clamp returns value saturated into the representable range of I24.
func (i I24) Clamp[Int Integer](value Int) I24 {
	if value < 0 {
		return I24(max(int64(value), -8388608))
	}
	return I24(min(uint64(value), 0x7fffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 24 bits.
func (i I24) Clip(bits int) I24 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I24(uint64(i)&m^b) - I24(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I24) Bit(index int) I24 {
	if index < 0 {
		index = 24 + index
	}
	return (i >> I24(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I24) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 24 + index
	}
	bit := I24(1) << I24(index)
	*i = I24.cast((*i &^ bit) | ((I24(v) & 1) << I24(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I24) Bits(lo, hi int) I24 {
	p := 24
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I24((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I24(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I24) SetBits[Int Integer](lo, hi int, v Int) {
	p := 24
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I24((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I24.cast((*i &^ mask) | ((I24(v) << I24(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I24) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 24 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I24) At(lo int, hi ...int) Range[I24] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 24 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 24 + last
		}
	}
	return Range[I24]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 8}
}

// Byte returns the byte at index idx.
func (i I24) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I24) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 24 + lo
	}
	mask := I24(uint64(0xff) << lo)
	*i = I24.cast((*i &^ mask) | ((I24(v) << uint(lo)) & mask))
}

// U25 is an 25-bit unsigned integer.
type U25 uint32

// AsU25 returns a U25 representing v reduced to 25 bits.
func AsU25[Int Integer](v Int) U25 { return U25.cast(U25(v)) }

func (U25) nbits() int           { return 25 }
func (U25) width() (w [25]uint8) { return }
func (u U25) mask() U25          { return 0x1ffffff }
func (u U25) cast() U25          { return u & u.mask() }

// Set assigns v reduced to 25 bits to u.
func (u *U25) Set[Int Integer](v Int) U25 { *u = U25(v).cast(); return *u }

// Add returns u+o reduced to 25 bits.
func (u U25) Add[Int Integer](o Int) U25 { return U25.cast(u + U25(o)) }

// Sub returns u-o reduced to 25 bits.
func (u U25) Sub[Int Integer](o Int) U25 { return U25.cast(u - U25(o)) }

// Inc returns u+1 reduced to 25 bits.
func (u U25) Inc() U25 { return U25.cast(u + 1) }

// Dec returns u-1 reduced to 25 bits.
func (u U25) Dec() U25 { return U25.cast(u - 1) }

// Mul returns u*o reduced to 25 bits.
func (u U25) Mul[Int Integer](o Int) U25 { return U25.cast(u * U25(o)) }

// Div returns u divided by o.
func (u U25) Div(o U25) U25 { return U25.cast(u / o) }

// Mod returns u modulo o.
func (u U25) Mod(o U25) U25 { return U25.cast(u % o) }

// And returns u&o reduced to 25 bits.
func (u U25) And[Int Integer](o Int) U25 { return U25.cast(u & U25(o)) }

// Or returns u|o reduced to 25 bits.
func (u U25) Or[Int Integer](o Int) U25 { return U25.cast(u | U25(o)) }

// Xor returns u^o reduced to 25 bits.
func (u U25) Xor[Int Integer](o Int) U25 { return U25.cast(u ^ U25(o)) }

// Shr returns u>>o reduced to 25 bits.
func (u U25) Shr[Int Integer](o Int) U25 { return U25.cast(u >> o) }

// Shl returns u<<o reduced to 25 bits.
func (u U25) Shl[Int Integer](o Int) U25 { return U25.cast(u << o) }

// Not returns bitwise complement of u reduced to 25 bits.
func (u U25) Not() U25 { return U25.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U25) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U25) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U25 value.
func (u U25) Signed() I25 { return I25.cast(I25(u)) }

// Clamp returns value saturated into the representable range of U25.
func (u U25) Clamp[Int Integer](value Int) U25 {
	return U25(min(uint64(max(value, 0)), 0x1ffffff))
}

// Clip masks u to a bits-wide low field.
func (u U25) Clip(bits int) U25 {
	m := U25(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U25) Bit(index int) U25 {
	if index < 0 {
		index = 25 + index
	}
	return (u >> U25(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U25) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 25 + index
	}
	bit := U25(1) << U25(index)
	*u = U25.cast((*u &^ bit) | ((U25(v) & 1) << U25(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U25) Bits(lo, hi int) U25 {
	p := 25
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U25((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U25(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U25) SetBits[Int Integer](lo, hi int, v Int) {
	p := 25
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U25((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U25.cast((*u &^ mask) | ((U25(v) << U25(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U25) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 25 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U25) At(lo int, hi ...int) Range[U25] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 25 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 25 + last
		}
	}
	return Range[U25]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (u U25) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U25) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 25 + lo
	}
	mask := U25(uint64(0xff) << lo)
	*u = U25.cast((*u &^ mask) | ((U25(v) << uint(lo)) & mask))
}

// I25 is an 25-bit signed integer in two's complement.
type I25 int32

// AsI25 returns a I25 representing v reduced to 25 bits.
func AsI25[Int Integer](v Int) I25 { return I25.cast(I25(v)) }

func (I25) nbits() int           { return 25 }
func (I25) width() (w [25]uint8) { return }
func (i I25) cast() I25          { return i << 7 >> 7 }

// Set assigns v reduced to 25 bits to u.
func (i *I25) Set[Int Integer](v Int) I25 { *i = I25(v).cast(); return *i }

// Add returns i+o reduced to 25 bits.
func (i I25) Add[Int Integer](o Int) I25 { return I25.cast(i + I25(o)) }

// Sub returns i-o reduced to 25 bits.
func (i I25) Sub[Int Integer](o Int) I25 { return I25.cast(i - I25(o)) }

// Inc returns i+1 reduced to 25 bits.
func (i I25) Inc() I25 { return I25.cast(i + 1) }

// Dec returns i-1 reduced to 25 bits.
func (i I25) Dec() I25 { return I25.cast(i - 1) }

// Mul returns i*o reduced to 25 bits.
func (i I25) Mul[Int Integer](o Int) I25 { return I25.cast(i * I25(o)) }

// Div returns i divided by o.
func (i I25) Div(o I25) I25 { return I25.cast(i / o) }

// Mod returns i modulo o.
func (i I25) Mod(o I25) I25 { return I25.cast(i % o) }

// And returns i&o reduced to 25 bits.
func (i I25) And[Int Integer](o Int) I25 { return I25.cast(i & I25(o)) }

// Or returns i|o reduced to 25 bits.
func (i I25) Or[Int Integer](o Int) I25 { return I25.cast(i | I25(o)) }

// Xor returns i^o reduced to 25 bits.
func (i I25) Xor[Int Integer](o Int) I25 { return I25.cast(i ^ I25(o)) }

// Shr returns i>>o reduced to 25 bits.
func (i I25) Shr[Int Integer](o Int) I25 { return I25.cast(i >> o) }

// Shl returns i<<o reduced to 25 bits.
func (i I25) Shl[Int Integer](o Int) I25 { return I25.cast(i << o) }

// Not returns bitwise complement of i reduced to 25 bits.
func (i I25) Not() I25 { return I25.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I25) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I25) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U25 bit pattern.
func (i I25) Unsigned() U25 { return U25.cast(U25(i)) }

// Clamp returns value saturated into the representable range of I25.
func (i I25) Clamp[Int Integer](value Int) I25 {
	if value < 0 {
		return I25(max(int64(value), -16777216))
	}
	return I25(min(uint64(value), 0xffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 25 bits.
func (i I25) Clip(bits int) I25 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I25(uint64(i)&m^b) - I25(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I25) Bit(index int) I25 {
	if index < 0 {
		index = 25 + index
	}
	return (i >> I25(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I25) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 25 + index
	}
	bit := I25(1) << I25(index)
	*i = I25.cast((*i &^ bit) | ((I25(v) & 1) << I25(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I25) Bits(lo, hi int) I25 {
	p := 25
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I25((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I25(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I25) SetBits[Int Integer](lo, hi int, v Int) {
	p := 25
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I25((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I25.cast((*i &^ mask) | ((I25(v) << I25(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I25) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 25 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I25) At(lo int, hi ...int) Range[I25] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 25 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 25 + last
		}
	}
	return Range[I25]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (i I25) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I25) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 25 + lo
	}
	mask := I25(uint64(0xff) << lo)
	*i = I25.cast((*i &^ mask) | ((I25(v) << uint(lo)) & mask))
}

// U26 is an 26-bit unsigned integer.
type U26 uint32

// AsU26 returns a U26 representing v reduced to 26 bits.
func AsU26[Int Integer](v Int) U26 { return U26.cast(U26(v)) }

func (U26) nbits() int           { return 26 }
func (U26) width() (w [26]uint8) { return }
func (u U26) mask() U26          { return 0x3ffffff }
func (u U26) cast() U26          { return u & u.mask() }

// Set assigns v reduced to 26 bits to u.
func (u *U26) Set[Int Integer](v Int) U26 { *u = U26(v).cast(); return *u }

// Add returns u+o reduced to 26 bits.
func (u U26) Add[Int Integer](o Int) U26 { return U26.cast(u + U26(o)) }

// Sub returns u-o reduced to 26 bits.
func (u U26) Sub[Int Integer](o Int) U26 { return U26.cast(u - U26(o)) }

// Inc returns u+1 reduced to 26 bits.
func (u U26) Inc() U26 { return U26.cast(u + 1) }

// Dec returns u-1 reduced to 26 bits.
func (u U26) Dec() U26 { return U26.cast(u - 1) }

// Mul returns u*o reduced to 26 bits.
func (u U26) Mul[Int Integer](o Int) U26 { return U26.cast(u * U26(o)) }

// Div returns u divided by o.
func (u U26) Div(o U26) U26 { return U26.cast(u / o) }

// Mod returns u modulo o.
func (u U26) Mod(o U26) U26 { return U26.cast(u % o) }

// And returns u&o reduced to 26 bits.
func (u U26) And[Int Integer](o Int) U26 { return U26.cast(u & U26(o)) }

// Or returns u|o reduced to 26 bits.
func (u U26) Or[Int Integer](o Int) U26 { return U26.cast(u | U26(o)) }

// Xor returns u^o reduced to 26 bits.
func (u U26) Xor[Int Integer](o Int) U26 { return U26.cast(u ^ U26(o)) }

// Shr returns u>>o reduced to 26 bits.
func (u U26) Shr[Int Integer](o Int) U26 { return U26.cast(u >> o) }

// Shl returns u<<o reduced to 26 bits.
func (u U26) Shl[Int Integer](o Int) U26 { return U26.cast(u << o) }

// Not returns bitwise complement of u reduced to 26 bits.
func (u U26) Not() U26 { return U26.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U26) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U26) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U26 value.
func (u U26) Signed() I26 { return I26.cast(I26(u)) }

// Clamp returns value saturated into the representable range of U26.
func (u U26) Clamp[Int Integer](value Int) U26 {
	return U26(min(uint64(max(value, 0)), 0x3ffffff))
}

// Clip masks u to a bits-wide low field.
func (u U26) Clip(bits int) U26 {
	m := U26(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U26) Bit(index int) U26 {
	if index < 0 {
		index = 26 + index
	}
	return (u >> U26(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U26) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 26 + index
	}
	bit := U26(1) << U26(index)
	*u = U26.cast((*u &^ bit) | ((U26(v) & 1) << U26(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U26) Bits(lo, hi int) U26 {
	p := 26
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U26((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U26(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U26) SetBits[Int Integer](lo, hi int, v Int) {
	p := 26
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U26((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U26.cast((*u &^ mask) | ((U26(v) << U26(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U26) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 26 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U26) At(lo int, hi ...int) Range[U26] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 26 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 26 + last
		}
	}
	return Range[U26]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (u U26) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U26) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 26 + lo
	}
	mask := U26(uint64(0xff) << lo)
	*u = U26.cast((*u &^ mask) | ((U26(v) << uint(lo)) & mask))
}

// I26 is an 26-bit signed integer in two's complement.
type I26 int32

// AsI26 returns a I26 representing v reduced to 26 bits.
func AsI26[Int Integer](v Int) I26 { return I26.cast(I26(v)) }

func (I26) nbits() int           { return 26 }
func (I26) width() (w [26]uint8) { return }
func (i I26) cast() I26          { return i << 6 >> 6 }

// Set assigns v reduced to 26 bits to u.
func (i *I26) Set[Int Integer](v Int) I26 { *i = I26(v).cast(); return *i }

// Add returns i+o reduced to 26 bits.
func (i I26) Add[Int Integer](o Int) I26 { return I26.cast(i + I26(o)) }

// Sub returns i-o reduced to 26 bits.
func (i I26) Sub[Int Integer](o Int) I26 { return I26.cast(i - I26(o)) }

// Inc returns i+1 reduced to 26 bits.
func (i I26) Inc() I26 { return I26.cast(i + 1) }

// Dec returns i-1 reduced to 26 bits.
func (i I26) Dec() I26 { return I26.cast(i - 1) }

// Mul returns i*o reduced to 26 bits.
func (i I26) Mul[Int Integer](o Int) I26 { return I26.cast(i * I26(o)) }

// Div returns i divided by o.
func (i I26) Div(o I26) I26 { return I26.cast(i / o) }

// Mod returns i modulo o.
func (i I26) Mod(o I26) I26 { return I26.cast(i % o) }

// And returns i&o reduced to 26 bits.
func (i I26) And[Int Integer](o Int) I26 { return I26.cast(i & I26(o)) }

// Or returns i|o reduced to 26 bits.
func (i I26) Or[Int Integer](o Int) I26 { return I26.cast(i | I26(o)) }

// Xor returns i^o reduced to 26 bits.
func (i I26) Xor[Int Integer](o Int) I26 { return I26.cast(i ^ I26(o)) }

// Shr returns i>>o reduced to 26 bits.
func (i I26) Shr[Int Integer](o Int) I26 { return I26.cast(i >> o) }

// Shl returns i<<o reduced to 26 bits.
func (i I26) Shl[Int Integer](o Int) I26 { return I26.cast(i << o) }

// Not returns bitwise complement of i reduced to 26 bits.
func (i I26) Not() I26 { return I26.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I26) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I26) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U26 bit pattern.
func (i I26) Unsigned() U26 { return U26.cast(U26(i)) }

// Clamp returns value saturated into the representable range of I26.
func (i I26) Clamp[Int Integer](value Int) I26 {
	if value < 0 {
		return I26(max(int64(value), -33554432))
	}
	return I26(min(uint64(value), 0x1ffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 26 bits.
func (i I26) Clip(bits int) I26 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I26(uint64(i)&m^b) - I26(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I26) Bit(index int) I26 {
	if index < 0 {
		index = 26 + index
	}
	return (i >> I26(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I26) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 26 + index
	}
	bit := I26(1) << I26(index)
	*i = I26.cast((*i &^ bit) | ((I26(v) & 1) << I26(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I26) Bits(lo, hi int) I26 {
	p := 26
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I26((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I26(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I26) SetBits[Int Integer](lo, hi int, v Int) {
	p := 26
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I26((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I26.cast((*i &^ mask) | ((I26(v) << I26(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I26) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 26 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I26) At(lo int, hi ...int) Range[I26] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 26 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 26 + last
		}
	}
	return Range[I26]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (i I26) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I26) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 26 + lo
	}
	mask := I26(uint64(0xff) << lo)
	*i = I26.cast((*i &^ mask) | ((I26(v) << uint(lo)) & mask))
}

// U27 is an 27-bit unsigned integer.
type U27 uint32

// AsU27 returns a U27 representing v reduced to 27 bits.
func AsU27[Int Integer](v Int) U27 { return U27.cast(U27(v)) }

func (U27) nbits() int           { return 27 }
func (U27) width() (w [27]uint8) { return }
func (u U27) mask() U27          { return 0x7ffffff }
func (u U27) cast() U27          { return u & u.mask() }

// Set assigns v reduced to 27 bits to u.
func (u *U27) Set[Int Integer](v Int) U27 { *u = U27(v).cast(); return *u }

// Add returns u+o reduced to 27 bits.
func (u U27) Add[Int Integer](o Int) U27 { return U27.cast(u + U27(o)) }

// Sub returns u-o reduced to 27 bits.
func (u U27) Sub[Int Integer](o Int) U27 { return U27.cast(u - U27(o)) }

// Inc returns u+1 reduced to 27 bits.
func (u U27) Inc() U27 { return U27.cast(u + 1) }

// Dec returns u-1 reduced to 27 bits.
func (u U27) Dec() U27 { return U27.cast(u - 1) }

// Mul returns u*o reduced to 27 bits.
func (u U27) Mul[Int Integer](o Int) U27 { return U27.cast(u * U27(o)) }

// Div returns u divided by o.
func (u U27) Div(o U27) U27 { return U27.cast(u / o) }

// Mod returns u modulo o.
func (u U27) Mod(o U27) U27 { return U27.cast(u % o) }

// And returns u&o reduced to 27 bits.
func (u U27) And[Int Integer](o Int) U27 { return U27.cast(u & U27(o)) }

// Or returns u|o reduced to 27 bits.
func (u U27) Or[Int Integer](o Int) U27 { return U27.cast(u | U27(o)) }

// Xor returns u^o reduced to 27 bits.
func (u U27) Xor[Int Integer](o Int) U27 { return U27.cast(u ^ U27(o)) }

// Shr returns u>>o reduced to 27 bits.
func (u U27) Shr[Int Integer](o Int) U27 { return U27.cast(u >> o) }

// Shl returns u<<o reduced to 27 bits.
func (u U27) Shl[Int Integer](o Int) U27 { return U27.cast(u << o) }

// Not returns bitwise complement of u reduced to 27 bits.
func (u U27) Not() U27 { return U27.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U27) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U27) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U27 value.
func (u U27) Signed() I27 { return I27.cast(I27(u)) }

// Clamp returns value saturated into the representable range of U27.
func (u U27) Clamp[Int Integer](value Int) U27 {
	return U27(min(uint64(max(value, 0)), 0x7ffffff))
}

// Clip masks u to a bits-wide low field.
func (u U27) Clip(bits int) U27 {
	m := U27(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U27) Bit(index int) U27 {
	if index < 0 {
		index = 27 + index
	}
	return (u >> U27(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U27) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 27 + index
	}
	bit := U27(1) << U27(index)
	*u = U27.cast((*u &^ bit) | ((U27(v) & 1) << U27(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U27) Bits(lo, hi int) U27 {
	p := 27
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U27((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U27(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U27) SetBits[Int Integer](lo, hi int, v Int) {
	p := 27
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U27((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U27.cast((*u &^ mask) | ((U27(v) << U27(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U27) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 27 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U27) At(lo int, hi ...int) Range[U27] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 27 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 27 + last
		}
	}
	return Range[U27]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (u U27) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U27) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 27 + lo
	}
	mask := U27(uint64(0xff) << lo)
	*u = U27.cast((*u &^ mask) | ((U27(v) << uint(lo)) & mask))
}

// I27 is an 27-bit signed integer in two's complement.
type I27 int32

// AsI27 returns a I27 representing v reduced to 27 bits.
func AsI27[Int Integer](v Int) I27 { return I27.cast(I27(v)) }

func (I27) nbits() int           { return 27 }
func (I27) width() (w [27]uint8) { return }
func (i I27) cast() I27          { return i << 5 >> 5 }

// Set assigns v reduced to 27 bits to u.
func (i *I27) Set[Int Integer](v Int) I27 { *i = I27(v).cast(); return *i }

// Add returns i+o reduced to 27 bits.
func (i I27) Add[Int Integer](o Int) I27 { return I27.cast(i + I27(o)) }

// Sub returns i-o reduced to 27 bits.
func (i I27) Sub[Int Integer](o Int) I27 { return I27.cast(i - I27(o)) }

// Inc returns i+1 reduced to 27 bits.
func (i I27) Inc() I27 { return I27.cast(i + 1) }

// Dec returns i-1 reduced to 27 bits.
func (i I27) Dec() I27 { return I27.cast(i - 1) }

// Mul returns i*o reduced to 27 bits.
func (i I27) Mul[Int Integer](o Int) I27 { return I27.cast(i * I27(o)) }

// Div returns i divided by o.
func (i I27) Div(o I27) I27 { return I27.cast(i / o) }

// Mod returns i modulo o.
func (i I27) Mod(o I27) I27 { return I27.cast(i % o) }

// And returns i&o reduced to 27 bits.
func (i I27) And[Int Integer](o Int) I27 { return I27.cast(i & I27(o)) }

// Or returns i|o reduced to 27 bits.
func (i I27) Or[Int Integer](o Int) I27 { return I27.cast(i | I27(o)) }

// Xor returns i^o reduced to 27 bits.
func (i I27) Xor[Int Integer](o Int) I27 { return I27.cast(i ^ I27(o)) }

// Shr returns i>>o reduced to 27 bits.
func (i I27) Shr[Int Integer](o Int) I27 { return I27.cast(i >> o) }

// Shl returns i<<o reduced to 27 bits.
func (i I27) Shl[Int Integer](o Int) I27 { return I27.cast(i << o) }

// Not returns bitwise complement of i reduced to 27 bits.
func (i I27) Not() I27 { return I27.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I27) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I27) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U27 bit pattern.
func (i I27) Unsigned() U27 { return U27.cast(U27(i)) }

// Clamp returns value saturated into the representable range of I27.
func (i I27) Clamp[Int Integer](value Int) I27 {
	if value < 0 {
		return I27(max(int64(value), -67108864))
	}
	return I27(min(uint64(value), 0x3ffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 27 bits.
func (i I27) Clip(bits int) I27 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I27(uint64(i)&m^b) - I27(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I27) Bit(index int) I27 {
	if index < 0 {
		index = 27 + index
	}
	return (i >> I27(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I27) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 27 + index
	}
	bit := I27(1) << I27(index)
	*i = I27.cast((*i &^ bit) | ((I27(v) & 1) << I27(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I27) Bits(lo, hi int) I27 {
	p := 27
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I27((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I27(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I27) SetBits[Int Integer](lo, hi int, v Int) {
	p := 27
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I27((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I27.cast((*i &^ mask) | ((I27(v) << I27(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I27) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 27 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I27) At(lo int, hi ...int) Range[I27] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 27 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 27 + last
		}
	}
	return Range[I27]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (i I27) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I27) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 27 + lo
	}
	mask := I27(uint64(0xff) << lo)
	*i = I27.cast((*i &^ mask) | ((I27(v) << uint(lo)) & mask))
}

// U28 is an 28-bit unsigned integer.
type U28 uint32

// AsU28 returns a U28 representing v reduced to 28 bits.
func AsU28[Int Integer](v Int) U28 { return U28.cast(U28(v)) }

func (U28) nbits() int           { return 28 }
func (U28) width() (w [28]uint8) { return }
func (u U28) mask() U28          { return 0xfffffff }
func (u U28) cast() U28          { return u & u.mask() }

// Set assigns v reduced to 28 bits to u.
func (u *U28) Set[Int Integer](v Int) U28 { *u = U28(v).cast(); return *u }

// Add returns u+o reduced to 28 bits.
func (u U28) Add[Int Integer](o Int) U28 { return U28.cast(u + U28(o)) }

// Sub returns u-o reduced to 28 bits.
func (u U28) Sub[Int Integer](o Int) U28 { return U28.cast(u - U28(o)) }

// Inc returns u+1 reduced to 28 bits.
func (u U28) Inc() U28 { return U28.cast(u + 1) }

// Dec returns u-1 reduced to 28 bits.
func (u U28) Dec() U28 { return U28.cast(u - 1) }

// Mul returns u*o reduced to 28 bits.
func (u U28) Mul[Int Integer](o Int) U28 { return U28.cast(u * U28(o)) }

// Div returns u divided by o.
func (u U28) Div(o U28) U28 { return U28.cast(u / o) }

// Mod returns u modulo o.
func (u U28) Mod(o U28) U28 { return U28.cast(u % o) }

// And returns u&o reduced to 28 bits.
func (u U28) And[Int Integer](o Int) U28 { return U28.cast(u & U28(o)) }

// Or returns u|o reduced to 28 bits.
func (u U28) Or[Int Integer](o Int) U28 { return U28.cast(u | U28(o)) }

// Xor returns u^o reduced to 28 bits.
func (u U28) Xor[Int Integer](o Int) U28 { return U28.cast(u ^ U28(o)) }

// Shr returns u>>o reduced to 28 bits.
func (u U28) Shr[Int Integer](o Int) U28 { return U28.cast(u >> o) }

// Shl returns u<<o reduced to 28 bits.
func (u U28) Shl[Int Integer](o Int) U28 { return U28.cast(u << o) }

// Not returns bitwise complement of u reduced to 28 bits.
func (u U28) Not() U28 { return U28.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U28) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U28) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U28 value.
func (u U28) Signed() I28 { return I28.cast(I28(u)) }

// Clamp returns value saturated into the representable range of U28.
func (u U28) Clamp[Int Integer](value Int) U28 {
	return U28(min(uint64(max(value, 0)), 0xfffffff))
}

// Clip masks u to a bits-wide low field.
func (u U28) Clip(bits int) U28 {
	m := U28(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U28) Bit(index int) U28 {
	if index < 0 {
		index = 28 + index
	}
	return (u >> U28(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U28) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 28 + index
	}
	bit := U28(1) << U28(index)
	*u = U28.cast((*u &^ bit) | ((U28(v) & 1) << U28(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U28) Bits(lo, hi int) U28 {
	p := 28
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U28((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U28(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U28) SetBits[Int Integer](lo, hi int, v Int) {
	p := 28
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U28((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U28.cast((*u &^ mask) | ((U28(v) << U28(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U28) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 28 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U28) At(lo int, hi ...int) Range[U28] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 28 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 28 + last
		}
	}
	return Range[U28]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (u U28) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U28) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 28 + lo
	}
	mask := U28(uint64(0xff) << lo)
	*u = U28.cast((*u &^ mask) | ((U28(v) << uint(lo)) & mask))
}

// I28 is an 28-bit signed integer in two's complement.
type I28 int32

// AsI28 returns a I28 representing v reduced to 28 bits.
func AsI28[Int Integer](v Int) I28 { return I28.cast(I28(v)) }

func (I28) nbits() int           { return 28 }
func (I28) width() (w [28]uint8) { return }
func (i I28) cast() I28          { return i << 4 >> 4 }

// Set assigns v reduced to 28 bits to u.
func (i *I28) Set[Int Integer](v Int) I28 { *i = I28(v).cast(); return *i }

// Add returns i+o reduced to 28 bits.
func (i I28) Add[Int Integer](o Int) I28 { return I28.cast(i + I28(o)) }

// Sub returns i-o reduced to 28 bits.
func (i I28) Sub[Int Integer](o Int) I28 { return I28.cast(i - I28(o)) }

// Inc returns i+1 reduced to 28 bits.
func (i I28) Inc() I28 { return I28.cast(i + 1) }

// Dec returns i-1 reduced to 28 bits.
func (i I28) Dec() I28 { return I28.cast(i - 1) }

// Mul returns i*o reduced to 28 bits.
func (i I28) Mul[Int Integer](o Int) I28 { return I28.cast(i * I28(o)) }

// Div returns i divided by o.
func (i I28) Div(o I28) I28 { return I28.cast(i / o) }

// Mod returns i modulo o.
func (i I28) Mod(o I28) I28 { return I28.cast(i % o) }

// And returns i&o reduced to 28 bits.
func (i I28) And[Int Integer](o Int) I28 { return I28.cast(i & I28(o)) }

// Or returns i|o reduced to 28 bits.
func (i I28) Or[Int Integer](o Int) I28 { return I28.cast(i | I28(o)) }

// Xor returns i^o reduced to 28 bits.
func (i I28) Xor[Int Integer](o Int) I28 { return I28.cast(i ^ I28(o)) }

// Shr returns i>>o reduced to 28 bits.
func (i I28) Shr[Int Integer](o Int) I28 { return I28.cast(i >> o) }

// Shl returns i<<o reduced to 28 bits.
func (i I28) Shl[Int Integer](o Int) I28 { return I28.cast(i << o) }

// Not returns bitwise complement of i reduced to 28 bits.
func (i I28) Not() I28 { return I28.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I28) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I28) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U28 bit pattern.
func (i I28) Unsigned() U28 { return U28.cast(U28(i)) }

// Clamp returns value saturated into the representable range of I28.
func (i I28) Clamp[Int Integer](value Int) I28 {
	if value < 0 {
		return I28(max(int64(value), -134217728))
	}
	return I28(min(uint64(value), 0x7ffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 28 bits.
func (i I28) Clip(bits int) I28 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I28(uint64(i)&m^b) - I28(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I28) Bit(index int) I28 {
	if index < 0 {
		index = 28 + index
	}
	return (i >> I28(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I28) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 28 + index
	}
	bit := I28(1) << I28(index)
	*i = I28.cast((*i &^ bit) | ((I28(v) & 1) << I28(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I28) Bits(lo, hi int) I28 {
	p := 28
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I28((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I28(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I28) SetBits[Int Integer](lo, hi int, v Int) {
	p := 28
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I28((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I28.cast((*i &^ mask) | ((I28(v) << I28(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I28) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 28 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I28) At(lo int, hi ...int) Range[I28] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 28 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 28 + last
		}
	}
	return Range[I28]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (i I28) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I28) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 28 + lo
	}
	mask := I28(uint64(0xff) << lo)
	*i = I28.cast((*i &^ mask) | ((I28(v) << uint(lo)) & mask))
}

// U29 is an 29-bit unsigned integer.
type U29 uint32

// AsU29 returns a U29 representing v reduced to 29 bits.
func AsU29[Int Integer](v Int) U29 { return U29.cast(U29(v)) }

func (U29) nbits() int           { return 29 }
func (U29) width() (w [29]uint8) { return }
func (u U29) mask() U29          { return 0x1fffffff }
func (u U29) cast() U29          { return u & u.mask() }

// Set assigns v reduced to 29 bits to u.
func (u *U29) Set[Int Integer](v Int) U29 { *u = U29(v).cast(); return *u }

// Add returns u+o reduced to 29 bits.
func (u U29) Add[Int Integer](o Int) U29 { return U29.cast(u + U29(o)) }

// Sub returns u-o reduced to 29 bits.
func (u U29) Sub[Int Integer](o Int) U29 { return U29.cast(u - U29(o)) }

// Inc returns u+1 reduced to 29 bits.
func (u U29) Inc() U29 { return U29.cast(u + 1) }

// Dec returns u-1 reduced to 29 bits.
func (u U29) Dec() U29 { return U29.cast(u - 1) }

// Mul returns u*o reduced to 29 bits.
func (u U29) Mul[Int Integer](o Int) U29 { return U29.cast(u * U29(o)) }

// Div returns u divided by o.
func (u U29) Div(o U29) U29 { return U29.cast(u / o) }

// Mod returns u modulo o.
func (u U29) Mod(o U29) U29 { return U29.cast(u % o) }

// And returns u&o reduced to 29 bits.
func (u U29) And[Int Integer](o Int) U29 { return U29.cast(u & U29(o)) }

// Or returns u|o reduced to 29 bits.
func (u U29) Or[Int Integer](o Int) U29 { return U29.cast(u | U29(o)) }

// Xor returns u^o reduced to 29 bits.
func (u U29) Xor[Int Integer](o Int) U29 { return U29.cast(u ^ U29(o)) }

// Shr returns u>>o reduced to 29 bits.
func (u U29) Shr[Int Integer](o Int) U29 { return U29.cast(u >> o) }

// Shl returns u<<o reduced to 29 bits.
func (u U29) Shl[Int Integer](o Int) U29 { return U29.cast(u << o) }

// Not returns bitwise complement of u reduced to 29 bits.
func (u U29) Not() U29 { return U29.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U29) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U29) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U29 value.
func (u U29) Signed() I29 { return I29.cast(I29(u)) }

// Clamp returns value saturated into the representable range of U29.
func (u U29) Clamp[Int Integer](value Int) U29 {
	return U29(min(uint64(max(value, 0)), 0x1fffffff))
}

// Clip masks u to a bits-wide low field.
func (u U29) Clip(bits int) U29 {
	m := U29(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U29) Bit(index int) U29 {
	if index < 0 {
		index = 29 + index
	}
	return (u >> U29(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U29) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 29 + index
	}
	bit := U29(1) << U29(index)
	*u = U29.cast((*u &^ bit) | ((U29(v) & 1) << U29(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U29) Bits(lo, hi int) U29 {
	p := 29
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U29((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U29(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U29) SetBits[Int Integer](lo, hi int, v Int) {
	p := 29
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U29((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U29.cast((*u &^ mask) | ((U29(v) << U29(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U29) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 29 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U29) At(lo int, hi ...int) Range[U29] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 29 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 29 + last
		}
	}
	return Range[U29]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (u U29) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U29) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 29 + lo
	}
	mask := U29(uint64(0xff) << lo)
	*u = U29.cast((*u &^ mask) | ((U29(v) << uint(lo)) & mask))
}

// I29 is an 29-bit signed integer in two's complement.
type I29 int32

// AsI29 returns a I29 representing v reduced to 29 bits.
func AsI29[Int Integer](v Int) I29 { return I29.cast(I29(v)) }

func (I29) nbits() int           { return 29 }
func (I29) width() (w [29]uint8) { return }
func (i I29) cast() I29          { return i << 3 >> 3 }

// Set assigns v reduced to 29 bits to u.
func (i *I29) Set[Int Integer](v Int) I29 { *i = I29(v).cast(); return *i }

// Add returns i+o reduced to 29 bits.
func (i I29) Add[Int Integer](o Int) I29 { return I29.cast(i + I29(o)) }

// Sub returns i-o reduced to 29 bits.
func (i I29) Sub[Int Integer](o Int) I29 { return I29.cast(i - I29(o)) }

// Inc returns i+1 reduced to 29 bits.
func (i I29) Inc() I29 { return I29.cast(i + 1) }

// Dec returns i-1 reduced to 29 bits.
func (i I29) Dec() I29 { return I29.cast(i - 1) }

// Mul returns i*o reduced to 29 bits.
func (i I29) Mul[Int Integer](o Int) I29 { return I29.cast(i * I29(o)) }

// Div returns i divided by o.
func (i I29) Div(o I29) I29 { return I29.cast(i / o) }

// Mod returns i modulo o.
func (i I29) Mod(o I29) I29 { return I29.cast(i % o) }

// And returns i&o reduced to 29 bits.
func (i I29) And[Int Integer](o Int) I29 { return I29.cast(i & I29(o)) }

// Or returns i|o reduced to 29 bits.
func (i I29) Or[Int Integer](o Int) I29 { return I29.cast(i | I29(o)) }

// Xor returns i^o reduced to 29 bits.
func (i I29) Xor[Int Integer](o Int) I29 { return I29.cast(i ^ I29(o)) }

// Shr returns i>>o reduced to 29 bits.
func (i I29) Shr[Int Integer](o Int) I29 { return I29.cast(i >> o) }

// Shl returns i<<o reduced to 29 bits.
func (i I29) Shl[Int Integer](o Int) I29 { return I29.cast(i << o) }

// Not returns bitwise complement of i reduced to 29 bits.
func (i I29) Not() I29 { return I29.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I29) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I29) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U29 bit pattern.
func (i I29) Unsigned() U29 { return U29.cast(U29(i)) }

// Clamp returns value saturated into the representable range of I29.
func (i I29) Clamp[Int Integer](value Int) I29 {
	if value < 0 {
		return I29(max(int64(value), -268435456))
	}
	return I29(min(uint64(value), 0xfffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 29 bits.
func (i I29) Clip(bits int) I29 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I29(uint64(i)&m^b) - I29(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I29) Bit(index int) I29 {
	if index < 0 {
		index = 29 + index
	}
	return (i >> I29(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I29) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 29 + index
	}
	bit := I29(1) << I29(index)
	*i = I29.cast((*i &^ bit) | ((I29(v) & 1) << I29(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I29) Bits(lo, hi int) I29 {
	p := 29
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I29((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I29(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I29) SetBits[Int Integer](lo, hi int, v Int) {
	p := 29
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I29((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I29.cast((*i &^ mask) | ((I29(v) << I29(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I29) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 29 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I29) At(lo int, hi ...int) Range[I29] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 29 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 29 + last
		}
	}
	return Range[I29]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (i I29) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I29) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 29 + lo
	}
	mask := I29(uint64(0xff) << lo)
	*i = I29.cast((*i &^ mask) | ((I29(v) << uint(lo)) & mask))
}

// U30 is an 30-bit unsigned integer.
type U30 uint32

// AsU30 returns a U30 representing v reduced to 30 bits.
func AsU30[Int Integer](v Int) U30 { return U30.cast(U30(v)) }

func (U30) nbits() int           { return 30 }
func (U30) width() (w [30]uint8) { return }
func (u U30) mask() U30          { return 0x3fffffff }
func (u U30) cast() U30          { return u & u.mask() }

// Set assigns v reduced to 30 bits to u.
func (u *U30) Set[Int Integer](v Int) U30 { *u = U30(v).cast(); return *u }

// Add returns u+o reduced to 30 bits.
func (u U30) Add[Int Integer](o Int) U30 { return U30.cast(u + U30(o)) }

// Sub returns u-o reduced to 30 bits.
func (u U30) Sub[Int Integer](o Int) U30 { return U30.cast(u - U30(o)) }

// Inc returns u+1 reduced to 30 bits.
func (u U30) Inc() U30 { return U30.cast(u + 1) }

// Dec returns u-1 reduced to 30 bits.
func (u U30) Dec() U30 { return U30.cast(u - 1) }

// Mul returns u*o reduced to 30 bits.
func (u U30) Mul[Int Integer](o Int) U30 { return U30.cast(u * U30(o)) }

// Div returns u divided by o.
func (u U30) Div(o U30) U30 { return U30.cast(u / o) }

// Mod returns u modulo o.
func (u U30) Mod(o U30) U30 { return U30.cast(u % o) }

// And returns u&o reduced to 30 bits.
func (u U30) And[Int Integer](o Int) U30 { return U30.cast(u & U30(o)) }

// Or returns u|o reduced to 30 bits.
func (u U30) Or[Int Integer](o Int) U30 { return U30.cast(u | U30(o)) }

// Xor returns u^o reduced to 30 bits.
func (u U30) Xor[Int Integer](o Int) U30 { return U30.cast(u ^ U30(o)) }

// Shr returns u>>o reduced to 30 bits.
func (u U30) Shr[Int Integer](o Int) U30 { return U30.cast(u >> o) }

// Shl returns u<<o reduced to 30 bits.
func (u U30) Shl[Int Integer](o Int) U30 { return U30.cast(u << o) }

// Not returns bitwise complement of u reduced to 30 bits.
func (u U30) Not() U30 { return U30.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U30) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U30) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U30 value.
func (u U30) Signed() I30 { return I30.cast(I30(u)) }

// Clamp returns value saturated into the representable range of U30.
func (u U30) Clamp[Int Integer](value Int) U30 {
	return U30(min(uint64(max(value, 0)), 0x3fffffff))
}

// Clip masks u to a bits-wide low field.
func (u U30) Clip(bits int) U30 {
	m := U30(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U30) Bit(index int) U30 {
	if index < 0 {
		index = 30 + index
	}
	return (u >> U30(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U30) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 30 + index
	}
	bit := U30(1) << U30(index)
	*u = U30.cast((*u &^ bit) | ((U30(v) & 1) << U30(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U30) Bits(lo, hi int) U30 {
	p := 30
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U30((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U30(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U30) SetBits[Int Integer](lo, hi int, v Int) {
	p := 30
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U30((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U30.cast((*u &^ mask) | ((U30(v) << U30(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U30) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 30 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U30) At(lo int, hi ...int) Range[U30] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 30 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 30 + last
		}
	}
	return Range[U30]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (u U30) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U30) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 30 + lo
	}
	mask := U30(uint64(0xff) << lo)
	*u = U30.cast((*u &^ mask) | ((U30(v) << uint(lo)) & mask))
}

// I30 is an 30-bit signed integer in two's complement.
type I30 int32

// AsI30 returns a I30 representing v reduced to 30 bits.
func AsI30[Int Integer](v Int) I30 { return I30.cast(I30(v)) }

func (I30) nbits() int           { return 30 }
func (I30) width() (w [30]uint8) { return }
func (i I30) cast() I30          { return i << 2 >> 2 }

// Set assigns v reduced to 30 bits to u.
func (i *I30) Set[Int Integer](v Int) I30 { *i = I30(v).cast(); return *i }

// Add returns i+o reduced to 30 bits.
func (i I30) Add[Int Integer](o Int) I30 { return I30.cast(i + I30(o)) }

// Sub returns i-o reduced to 30 bits.
func (i I30) Sub[Int Integer](o Int) I30 { return I30.cast(i - I30(o)) }

// Inc returns i+1 reduced to 30 bits.
func (i I30) Inc() I30 { return I30.cast(i + 1) }

// Dec returns i-1 reduced to 30 bits.
func (i I30) Dec() I30 { return I30.cast(i - 1) }

// Mul returns i*o reduced to 30 bits.
func (i I30) Mul[Int Integer](o Int) I30 { return I30.cast(i * I30(o)) }

// Div returns i divided by o.
func (i I30) Div(o I30) I30 { return I30.cast(i / o) }

// Mod returns i modulo o.
func (i I30) Mod(o I30) I30 { return I30.cast(i % o) }

// And returns i&o reduced to 30 bits.
func (i I30) And[Int Integer](o Int) I30 { return I30.cast(i & I30(o)) }

// Or returns i|o reduced to 30 bits.
func (i I30) Or[Int Integer](o Int) I30 { return I30.cast(i | I30(o)) }

// Xor returns i^o reduced to 30 bits.
func (i I30) Xor[Int Integer](o Int) I30 { return I30.cast(i ^ I30(o)) }

// Shr returns i>>o reduced to 30 bits.
func (i I30) Shr[Int Integer](o Int) I30 { return I30.cast(i >> o) }

// Shl returns i<<o reduced to 30 bits.
func (i I30) Shl[Int Integer](o Int) I30 { return I30.cast(i << o) }

// Not returns bitwise complement of i reduced to 30 bits.
func (i I30) Not() I30 { return I30.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I30) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I30) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U30 bit pattern.
func (i I30) Unsigned() U30 { return U30.cast(U30(i)) }

// Clamp returns value saturated into the representable range of I30.
func (i I30) Clamp[Int Integer](value Int) I30 {
	if value < 0 {
		return I30(max(int64(value), -536870912))
	}
	return I30(min(uint64(value), 0x1fffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 30 bits.
func (i I30) Clip(bits int) I30 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I30(uint64(i)&m^b) - I30(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I30) Bit(index int) I30 {
	if index < 0 {
		index = 30 + index
	}
	return (i >> I30(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I30) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 30 + index
	}
	bit := I30(1) << I30(index)
	*i = I30.cast((*i &^ bit) | ((I30(v) & 1) << I30(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I30) Bits(lo, hi int) I30 {
	p := 30
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I30((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I30(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I30) SetBits[Int Integer](lo, hi int, v Int) {
	p := 30
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I30((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I30.cast((*i &^ mask) | ((I30(v) << I30(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I30) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 30 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I30) At(lo int, hi ...int) Range[I30] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 30 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 30 + last
		}
	}
	return Range[I30]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (i I30) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I30) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 30 + lo
	}
	mask := I30(uint64(0xff) << lo)
	*i = I30.cast((*i &^ mask) | ((I30(v) << uint(lo)) & mask))
}

// U31 is an 31-bit unsigned integer.
type U31 uint32

// AsU31 returns a U31 representing v reduced to 31 bits.
func AsU31[Int Integer](v Int) U31 { return U31.cast(U31(v)) }

func (U31) nbits() int           { return 31 }
func (U31) width() (w [31]uint8) { return }
func (u U31) mask() U31          { return 0x7fffffff }
func (u U31) cast() U31          { return u & u.mask() }

// Set assigns v reduced to 31 bits to u.
func (u *U31) Set[Int Integer](v Int) U31 { *u = U31(v).cast(); return *u }

// Add returns u+o reduced to 31 bits.
func (u U31) Add[Int Integer](o Int) U31 { return U31.cast(u + U31(o)) }

// Sub returns u-o reduced to 31 bits.
func (u U31) Sub[Int Integer](o Int) U31 { return U31.cast(u - U31(o)) }

// Inc returns u+1 reduced to 31 bits.
func (u U31) Inc() U31 { return U31.cast(u + 1) }

// Dec returns u-1 reduced to 31 bits.
func (u U31) Dec() U31 { return U31.cast(u - 1) }

// Mul returns u*o reduced to 31 bits.
func (u U31) Mul[Int Integer](o Int) U31 { return U31.cast(u * U31(o)) }

// Div returns u divided by o.
func (u U31) Div(o U31) U31 { return U31.cast(u / o) }

// Mod returns u modulo o.
func (u U31) Mod(o U31) U31 { return U31.cast(u % o) }

// And returns u&o reduced to 31 bits.
func (u U31) And[Int Integer](o Int) U31 { return U31.cast(u & U31(o)) }

// Or returns u|o reduced to 31 bits.
func (u U31) Or[Int Integer](o Int) U31 { return U31.cast(u | U31(o)) }

// Xor returns u^o reduced to 31 bits.
func (u U31) Xor[Int Integer](o Int) U31 { return U31.cast(u ^ U31(o)) }

// Shr returns u>>o reduced to 31 bits.
func (u U31) Shr[Int Integer](o Int) U31 { return U31.cast(u >> o) }

// Shl returns u<<o reduced to 31 bits.
func (u U31) Shl[Int Integer](o Int) U31 { return U31.cast(u << o) }

// Not returns bitwise complement of u reduced to 31 bits.
func (u U31) Not() U31 { return U31.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U31) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U31) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U31 value.
func (u U31) Signed() I31 { return I31.cast(I31(u)) }

// Clamp returns value saturated into the representable range of U31.
func (u U31) Clamp[Int Integer](value Int) U31 {
	return U31(min(uint64(max(value, 0)), 0x7fffffff))
}

// Clip masks u to a bits-wide low field.
func (u U31) Clip(bits int) U31 {
	m := U31(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U31) Bit(index int) U31 {
	if index < 0 {
		index = 31 + index
	}
	return (u >> U31(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U31) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 31 + index
	}
	bit := U31(1) << U31(index)
	*u = U31.cast((*u &^ bit) | ((U31(v) & 1) << U31(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U31) Bits(lo, hi int) U31 {
	p := 31
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U31((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U31(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U31) SetBits[Int Integer](lo, hi int, v Int) {
	p := 31
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U31((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U31.cast((*u &^ mask) | ((U31(v) << U31(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U31) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 31 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U31) At(lo int, hi ...int) Range[U31] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 31 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 31 + last
		}
	}
	return Range[U31]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (u U31) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U31) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 31 + lo
	}
	mask := U31(uint64(0xff) << lo)
	*u = U31.cast((*u &^ mask) | ((U31(v) << uint(lo)) & mask))
}

// I31 is an 31-bit signed integer in two's complement.
type I31 int32

// AsI31 returns a I31 representing v reduced to 31 bits.
func AsI31[Int Integer](v Int) I31 { return I31.cast(I31(v)) }

func (I31) nbits() int           { return 31 }
func (I31) width() (w [31]uint8) { return }
func (i I31) cast() I31          { return i << 1 >> 1 }

// Set assigns v reduced to 31 bits to u.
func (i *I31) Set[Int Integer](v Int) I31 { *i = I31(v).cast(); return *i }

// Add returns i+o reduced to 31 bits.
func (i I31) Add[Int Integer](o Int) I31 { return I31.cast(i + I31(o)) }

// Sub returns i-o reduced to 31 bits.
func (i I31) Sub[Int Integer](o Int) I31 { return I31.cast(i - I31(o)) }

// Inc returns i+1 reduced to 31 bits.
func (i I31) Inc() I31 { return I31.cast(i + 1) }

// Dec returns i-1 reduced to 31 bits.
func (i I31) Dec() I31 { return I31.cast(i - 1) }

// Mul returns i*o reduced to 31 bits.
func (i I31) Mul[Int Integer](o Int) I31 { return I31.cast(i * I31(o)) }

// Div returns i divided by o.
func (i I31) Div(o I31) I31 { return I31.cast(i / o) }

// Mod returns i modulo o.
func (i I31) Mod(o I31) I31 { return I31.cast(i % o) }

// And returns i&o reduced to 31 bits.
func (i I31) And[Int Integer](o Int) I31 { return I31.cast(i & I31(o)) }

// Or returns i|o reduced to 31 bits.
func (i I31) Or[Int Integer](o Int) I31 { return I31.cast(i | I31(o)) }

// Xor returns i^o reduced to 31 bits.
func (i I31) Xor[Int Integer](o Int) I31 { return I31.cast(i ^ I31(o)) }

// Shr returns i>>o reduced to 31 bits.
func (i I31) Shr[Int Integer](o Int) I31 { return I31.cast(i >> o) }

// Shl returns i<<o reduced to 31 bits.
func (i I31) Shl[Int Integer](o Int) I31 { return I31.cast(i << o) }

// Not returns bitwise complement of i reduced to 31 bits.
func (i I31) Not() I31 { return I31.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I31) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I31) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U31 bit pattern.
func (i I31) Unsigned() U31 { return U31.cast(U31(i)) }

// Clamp returns value saturated into the representable range of I31.
func (i I31) Clamp[Int Integer](value Int) I31 {
	if value < 0 {
		return I31(max(int64(value), -1073741824))
	}
	return I31(min(uint64(value), 0x3fffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 31 bits.
func (i I31) Clip(bits int) I31 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I31(uint64(i)&m^b) - I31(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I31) Bit(index int) I31 {
	if index < 0 {
		index = 31 + index
	}
	return (i >> I31(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I31) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 31 + index
	}
	bit := I31(1) << I31(index)
	*i = I31.cast((*i &^ bit) | ((I31(v) & 1) << I31(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I31) Bits(lo, hi int) I31 {
	p := 31
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I31((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I31(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I31) SetBits[Int Integer](lo, hi int, v Int) {
	p := 31
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I31((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I31.cast((*i &^ mask) | ((I31(v) << I31(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I31) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 31 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I31) At(lo int, hi ...int) Range[I31] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 31 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 31 + last
		}
	}
	return Range[I31]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (i I31) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I31) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 31 + lo
	}
	mask := I31(uint64(0xff) << lo)
	*i = I31.cast((*i &^ mask) | ((I31(v) << uint(lo)) & mask))
}

// U32 is an 32-bit unsigned integer.
type U32 uint32

// AsU32 returns a U32 representing v reduced to 32 bits.
func AsU32[Int Integer](v Int) U32 { return U32.cast(U32(v)) }

func (U32) nbits() int           { return 32 }
func (U32) width() (w [32]uint8) { return }
func (u U32) mask() U32          { return 0xffffffff }
func (u U32) cast() U32          { return u & u.mask() }

// Set assigns v reduced to 32 bits to u.
func (u *U32) Set[Int Integer](v Int) U32 { *u = U32(v).cast(); return *u }

// Add returns u+o reduced to 32 bits.
func (u U32) Add[Int Integer](o Int) U32 { return U32.cast(u + U32(o)) }

// Sub returns u-o reduced to 32 bits.
func (u U32) Sub[Int Integer](o Int) U32 { return U32.cast(u - U32(o)) }

// Inc returns u+1 reduced to 32 bits.
func (u U32) Inc() U32 { return U32.cast(u + 1) }

// Dec returns u-1 reduced to 32 bits.
func (u U32) Dec() U32 { return U32.cast(u - 1) }

// Mul returns u*o reduced to 32 bits.
func (u U32) Mul[Int Integer](o Int) U32 { return U32.cast(u * U32(o)) }

// Div returns u divided by o.
func (u U32) Div(o U32) U32 { return U32.cast(u / o) }

// Mod returns u modulo o.
func (u U32) Mod(o U32) U32 { return U32.cast(u % o) }

// And returns u&o reduced to 32 bits.
func (u U32) And[Int Integer](o Int) U32 { return U32.cast(u & U32(o)) }

// Or returns u|o reduced to 32 bits.
func (u U32) Or[Int Integer](o Int) U32 { return U32.cast(u | U32(o)) }

// Xor returns u^o reduced to 32 bits.
func (u U32) Xor[Int Integer](o Int) U32 { return U32.cast(u ^ U32(o)) }

// Shr returns u>>o reduced to 32 bits.
func (u U32) Shr[Int Integer](o Int) U32 { return U32.cast(u >> o) }

// Shl returns u<<o reduced to 32 bits.
func (u U32) Shl[Int Integer](o Int) U32 { return U32.cast(u << o) }

// Not returns bitwise complement of u reduced to 32 bits.
func (u U32) Not() U32 { return U32.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U32) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U32) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U32 value.
func (u U32) Signed() I32 { return I32.cast(I32(u)) }

// Clamp returns value saturated into the representable range of U32.
func (u U32) Clamp[Int Integer](value Int) U32 {
	return U32(min(uint64(max(value, 0)), 0xffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U32) Clip(bits int) U32 {
	m := U32(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U32) Bit(index int) U32 {
	if index < 0 {
		index = 32 + index
	}
	return (u >> U32(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U32) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 32 + index
	}
	bit := U32(1) << U32(index)
	*u = U32.cast((*u &^ bit) | ((U32(v) & 1) << U32(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U32) Bits(lo, hi int) U32 {
	p := 32
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U32((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U32(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U32) SetBits[Int Integer](lo, hi int, v Int) {
	p := 32
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U32((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U32.cast((*u &^ mask) | ((U32(v) << U32(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U32) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 32 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U32) At(lo int, hi ...int) Range[U32] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 32 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 32 + last
		}
	}
	return Range[U32]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (u U32) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U32) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 32 + lo
	}
	mask := U32(uint64(0xff) << lo)
	*u = U32.cast((*u &^ mask) | ((U32(v) << uint(lo)) & mask))
}

// I32 is an 32-bit signed integer in two's complement.
type I32 int32

// AsI32 returns a I32 representing v reduced to 32 bits.
func AsI32[Int Integer](v Int) I32 { return I32.cast(I32(v)) }

func (I32) nbits() int           { return 32 }
func (I32) width() (w [32]uint8) { return }
func (i I32) cast() I32          { return i }

// Set assigns v reduced to 32 bits to u.
func (i *I32) Set[Int Integer](v Int) I32 { *i = I32(v).cast(); return *i }

// Add returns i+o reduced to 32 bits.
func (i I32) Add[Int Integer](o Int) I32 { return I32.cast(i + I32(o)) }

// Sub returns i-o reduced to 32 bits.
func (i I32) Sub[Int Integer](o Int) I32 { return I32.cast(i - I32(o)) }

// Inc returns i+1 reduced to 32 bits.
func (i I32) Inc() I32 { return I32.cast(i + 1) }

// Dec returns i-1 reduced to 32 bits.
func (i I32) Dec() I32 { return I32.cast(i - 1) }

// Mul returns i*o reduced to 32 bits.
func (i I32) Mul[Int Integer](o Int) I32 { return I32.cast(i * I32(o)) }

// Div returns i divided by o.
func (i I32) Div(o I32) I32 { return I32.cast(i / o) }

// Mod returns i modulo o.
func (i I32) Mod(o I32) I32 { return I32.cast(i % o) }

// And returns i&o reduced to 32 bits.
func (i I32) And[Int Integer](o Int) I32 { return I32.cast(i & I32(o)) }

// Or returns i|o reduced to 32 bits.
func (i I32) Or[Int Integer](o Int) I32 { return I32.cast(i | I32(o)) }

// Xor returns i^o reduced to 32 bits.
func (i I32) Xor[Int Integer](o Int) I32 { return I32.cast(i ^ I32(o)) }

// Shr returns i>>o reduced to 32 bits.
func (i I32) Shr[Int Integer](o Int) I32 { return I32.cast(i >> o) }

// Shl returns i<<o reduced to 32 bits.
func (i I32) Shl[Int Integer](o Int) I32 { return I32.cast(i << o) }

// Not returns bitwise complement of i reduced to 32 bits.
func (i I32) Not() I32 { return I32.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I32) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I32) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U32 bit pattern.
func (i I32) Unsigned() U32 { return U32.cast(U32(i)) }

// Clamp returns value saturated into the representable range of I32.
func (i I32) Clamp[Int Integer](value Int) I32 {
	if value < 0 {
		return I32(max(int64(value), -2147483648))
	}
	return I32(min(uint64(value), 0x7fffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 32 bits.
func (i I32) Clip(bits int) I32 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I32(uint64(i)&m^b) - I32(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I32) Bit(index int) I32 {
	if index < 0 {
		index = 32 + index
	}
	return (i >> I32(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I32) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 32 + index
	}
	bit := I32(1) << I32(index)
	*i = I32.cast((*i &^ bit) | ((I32(v) & 1) << I32(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I32) Bits(lo, hi int) I32 {
	p := 32
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I32((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I32(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I32) SetBits[Int Integer](lo, hi int, v Int) {
	p := 32
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I32((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I32.cast((*i &^ mask) | ((I32(v) << I32(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I32) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 32 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I32) At(lo int, hi ...int) Range[I32] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 32 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 32 + last
		}
	}
	return Range[I32]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (i I32) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I32) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 32 + lo
	}
	mask := I32(uint64(0xff) << lo)
	*i = I32.cast((*i &^ mask) | ((I32(v) << uint(lo)) & mask))
}

// U33 is an 33-bit unsigned integer.
type U33 uint64

// AsU33 returns a U33 representing v reduced to 33 bits.
func AsU33[Int Integer](v Int) U33 { return U33.cast(U33(v)) }

func (U33) nbits() int           { return 33 }
func (U33) width() (w [33]uint8) { return }
func (u U33) mask() U33          { return 0x1ffffffff }
func (u U33) cast() U33          { return u & u.mask() }

// Set assigns v reduced to 33 bits to u.
func (u *U33) Set[Int Integer](v Int) U33 { *u = U33(v).cast(); return *u }

// Add returns u+o reduced to 33 bits.
func (u U33) Add[Int Integer](o Int) U33 { return U33.cast(u + U33(o)) }

// Sub returns u-o reduced to 33 bits.
func (u U33) Sub[Int Integer](o Int) U33 { return U33.cast(u - U33(o)) }

// Inc returns u+1 reduced to 33 bits.
func (u U33) Inc() U33 { return U33.cast(u + 1) }

// Dec returns u-1 reduced to 33 bits.
func (u U33) Dec() U33 { return U33.cast(u - 1) }

// Mul returns u*o reduced to 33 bits.
func (u U33) Mul[Int Integer](o Int) U33 { return U33.cast(u * U33(o)) }

// Div returns u divided by o.
func (u U33) Div(o U33) U33 { return U33.cast(u / o) }

// Mod returns u modulo o.
func (u U33) Mod(o U33) U33 { return U33.cast(u % o) }

// And returns u&o reduced to 33 bits.
func (u U33) And[Int Integer](o Int) U33 { return U33.cast(u & U33(o)) }

// Or returns u|o reduced to 33 bits.
func (u U33) Or[Int Integer](o Int) U33 { return U33.cast(u | U33(o)) }

// Xor returns u^o reduced to 33 bits.
func (u U33) Xor[Int Integer](o Int) U33 { return U33.cast(u ^ U33(o)) }

// Shr returns u>>o reduced to 33 bits.
func (u U33) Shr[Int Integer](o Int) U33 { return U33.cast(u >> o) }

// Shl returns u<<o reduced to 33 bits.
func (u U33) Shl[Int Integer](o Int) U33 { return U33.cast(u << o) }

// Not returns bitwise complement of u reduced to 33 bits.
func (u U33) Not() U33 { return U33.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U33) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U33) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U33 value.
func (u U33) Signed() I33 { return I33.cast(I33(u)) }

// Clamp returns value saturated into the representable range of U33.
func (u U33) Clamp[Int Integer](value Int) U33 {
	return U33(min(uint64(max(value, 0)), 0x1ffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U33) Clip(bits int) U33 {
	m := U33(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U33) Bit(index int) U33 {
	if index < 0 {
		index = 33 + index
	}
	return (u >> U33(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U33) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 33 + index
	}
	bit := U33(1) << U33(index)
	*u = U33.cast((*u &^ bit) | ((U33(v) & 1) << U33(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U33) Bits(lo, hi int) U33 {
	p := 33
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U33((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U33(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U33) SetBits[Int Integer](lo, hi int, v Int) {
	p := 33
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U33((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U33.cast((*u &^ mask) | ((U33(v) << U33(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U33) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 33 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U33) At(lo int, hi ...int) Range[U33] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 33 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 33 + last
		}
	}
	return Range[U33]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 31}
}

// Byte returns the byte at index idx.
func (u U33) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U33) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 33 + lo
	}
	mask := U33(uint64(0xff) << lo)
	*u = U33.cast((*u &^ mask) | ((U33(v) << uint(lo)) & mask))
}

// I33 is an 33-bit signed integer in two's complement.
type I33 int64

// AsI33 returns a I33 representing v reduced to 33 bits.
func AsI33[Int Integer](v Int) I33 { return I33.cast(I33(v)) }

func (I33) nbits() int           { return 33 }
func (I33) width() (w [33]uint8) { return }
func (i I33) cast() I33          { return i << 31 >> 31 }

// Set assigns v reduced to 33 bits to u.
func (i *I33) Set[Int Integer](v Int) I33 { *i = I33(v).cast(); return *i }

// Add returns i+o reduced to 33 bits.
func (i I33) Add[Int Integer](o Int) I33 { return I33.cast(i + I33(o)) }

// Sub returns i-o reduced to 33 bits.
func (i I33) Sub[Int Integer](o Int) I33 { return I33.cast(i - I33(o)) }

// Inc returns i+1 reduced to 33 bits.
func (i I33) Inc() I33 { return I33.cast(i + 1) }

// Dec returns i-1 reduced to 33 bits.
func (i I33) Dec() I33 { return I33.cast(i - 1) }

// Mul returns i*o reduced to 33 bits.
func (i I33) Mul[Int Integer](o Int) I33 { return I33.cast(i * I33(o)) }

// Div returns i divided by o.
func (i I33) Div(o I33) I33 { return I33.cast(i / o) }

// Mod returns i modulo o.
func (i I33) Mod(o I33) I33 { return I33.cast(i % o) }

// And returns i&o reduced to 33 bits.
func (i I33) And[Int Integer](o Int) I33 { return I33.cast(i & I33(o)) }

// Or returns i|o reduced to 33 bits.
func (i I33) Or[Int Integer](o Int) I33 { return I33.cast(i | I33(o)) }

// Xor returns i^o reduced to 33 bits.
func (i I33) Xor[Int Integer](o Int) I33 { return I33.cast(i ^ I33(o)) }

// Shr returns i>>o reduced to 33 bits.
func (i I33) Shr[Int Integer](o Int) I33 { return I33.cast(i >> o) }

// Shl returns i<<o reduced to 33 bits.
func (i I33) Shl[Int Integer](o Int) I33 { return I33.cast(i << o) }

// Not returns bitwise complement of i reduced to 33 bits.
func (i I33) Not() I33 { return I33.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I33) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I33) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U33 bit pattern.
func (i I33) Unsigned() U33 { return U33.cast(U33(i)) }

// Clamp returns value saturated into the representable range of I33.
func (i I33) Clamp[Int Integer](value Int) I33 {
	if value < 0 {
		return I33(max(int64(value), -4294967296))
	}
	return I33(min(uint64(value), 0xffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 33 bits.
func (i I33) Clip(bits int) I33 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I33(uint64(i)&m^b) - I33(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I33) Bit(index int) I33 {
	if index < 0 {
		index = 33 + index
	}
	return (i >> I33(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I33) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 33 + index
	}
	bit := I33(1) << I33(index)
	*i = I33.cast((*i &^ bit) | ((I33(v) & 1) << I33(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I33) Bits(lo, hi int) I33 {
	p := 33
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I33((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I33(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I33) SetBits[Int Integer](lo, hi int, v Int) {
	p := 33
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I33((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I33.cast((*i &^ mask) | ((I33(v) << I33(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I33) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 33 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I33) At(lo int, hi ...int) Range[I33] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 33 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 33 + last
		}
	}
	return Range[I33]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 31}
}

// Byte returns the byte at index idx.
func (i I33) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I33) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 33 + lo
	}
	mask := I33(uint64(0xff) << lo)
	*i = I33.cast((*i &^ mask) | ((I33(v) << uint(lo)) & mask))
}

// U34 is an 34-bit unsigned integer.
type U34 uint64

// AsU34 returns a U34 representing v reduced to 34 bits.
func AsU34[Int Integer](v Int) U34 { return U34.cast(U34(v)) }

func (U34) nbits() int           { return 34 }
func (U34) width() (w [34]uint8) { return }
func (u U34) mask() U34          { return 0x3ffffffff }
func (u U34) cast() U34          { return u & u.mask() }

// Set assigns v reduced to 34 bits to u.
func (u *U34) Set[Int Integer](v Int) U34 { *u = U34(v).cast(); return *u }

// Add returns u+o reduced to 34 bits.
func (u U34) Add[Int Integer](o Int) U34 { return U34.cast(u + U34(o)) }

// Sub returns u-o reduced to 34 bits.
func (u U34) Sub[Int Integer](o Int) U34 { return U34.cast(u - U34(o)) }

// Inc returns u+1 reduced to 34 bits.
func (u U34) Inc() U34 { return U34.cast(u + 1) }

// Dec returns u-1 reduced to 34 bits.
func (u U34) Dec() U34 { return U34.cast(u - 1) }

// Mul returns u*o reduced to 34 bits.
func (u U34) Mul[Int Integer](o Int) U34 { return U34.cast(u * U34(o)) }

// Div returns u divided by o.
func (u U34) Div(o U34) U34 { return U34.cast(u / o) }

// Mod returns u modulo o.
func (u U34) Mod(o U34) U34 { return U34.cast(u % o) }

// And returns u&o reduced to 34 bits.
func (u U34) And[Int Integer](o Int) U34 { return U34.cast(u & U34(o)) }

// Or returns u|o reduced to 34 bits.
func (u U34) Or[Int Integer](o Int) U34 { return U34.cast(u | U34(o)) }

// Xor returns u^o reduced to 34 bits.
func (u U34) Xor[Int Integer](o Int) U34 { return U34.cast(u ^ U34(o)) }

// Shr returns u>>o reduced to 34 bits.
func (u U34) Shr[Int Integer](o Int) U34 { return U34.cast(u >> o) }

// Shl returns u<<o reduced to 34 bits.
func (u U34) Shl[Int Integer](o Int) U34 { return U34.cast(u << o) }

// Not returns bitwise complement of u reduced to 34 bits.
func (u U34) Not() U34 { return U34.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U34) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U34) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U34 value.
func (u U34) Signed() I34 { return I34.cast(I34(u)) }

// Clamp returns value saturated into the representable range of U34.
func (u U34) Clamp[Int Integer](value Int) U34 {
	return U34(min(uint64(max(value, 0)), 0x3ffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U34) Clip(bits int) U34 {
	m := U34(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U34) Bit(index int) U34 {
	if index < 0 {
		index = 34 + index
	}
	return (u >> U34(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U34) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 34 + index
	}
	bit := U34(1) << U34(index)
	*u = U34.cast((*u &^ bit) | ((U34(v) & 1) << U34(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U34) Bits(lo, hi int) U34 {
	p := 34
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U34((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U34(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U34) SetBits[Int Integer](lo, hi int, v Int) {
	p := 34
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U34((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U34.cast((*u &^ mask) | ((U34(v) << U34(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U34) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 34 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U34) At(lo int, hi ...int) Range[U34] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 34 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 34 + last
		}
	}
	return Range[U34]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 30}
}

// Byte returns the byte at index idx.
func (u U34) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U34) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 34 + lo
	}
	mask := U34(uint64(0xff) << lo)
	*u = U34.cast((*u &^ mask) | ((U34(v) << uint(lo)) & mask))
}

// I34 is an 34-bit signed integer in two's complement.
type I34 int64

// AsI34 returns a I34 representing v reduced to 34 bits.
func AsI34[Int Integer](v Int) I34 { return I34.cast(I34(v)) }

func (I34) nbits() int           { return 34 }
func (I34) width() (w [34]uint8) { return }
func (i I34) cast() I34          { return i << 30 >> 30 }

// Set assigns v reduced to 34 bits to u.
func (i *I34) Set[Int Integer](v Int) I34 { *i = I34(v).cast(); return *i }

// Add returns i+o reduced to 34 bits.
func (i I34) Add[Int Integer](o Int) I34 { return I34.cast(i + I34(o)) }

// Sub returns i-o reduced to 34 bits.
func (i I34) Sub[Int Integer](o Int) I34 { return I34.cast(i - I34(o)) }

// Inc returns i+1 reduced to 34 bits.
func (i I34) Inc() I34 { return I34.cast(i + 1) }

// Dec returns i-1 reduced to 34 bits.
func (i I34) Dec() I34 { return I34.cast(i - 1) }

// Mul returns i*o reduced to 34 bits.
func (i I34) Mul[Int Integer](o Int) I34 { return I34.cast(i * I34(o)) }

// Div returns i divided by o.
func (i I34) Div(o I34) I34 { return I34.cast(i / o) }

// Mod returns i modulo o.
func (i I34) Mod(o I34) I34 { return I34.cast(i % o) }

// And returns i&o reduced to 34 bits.
func (i I34) And[Int Integer](o Int) I34 { return I34.cast(i & I34(o)) }

// Or returns i|o reduced to 34 bits.
func (i I34) Or[Int Integer](o Int) I34 { return I34.cast(i | I34(o)) }

// Xor returns i^o reduced to 34 bits.
func (i I34) Xor[Int Integer](o Int) I34 { return I34.cast(i ^ I34(o)) }

// Shr returns i>>o reduced to 34 bits.
func (i I34) Shr[Int Integer](o Int) I34 { return I34.cast(i >> o) }

// Shl returns i<<o reduced to 34 bits.
func (i I34) Shl[Int Integer](o Int) I34 { return I34.cast(i << o) }

// Not returns bitwise complement of i reduced to 34 bits.
func (i I34) Not() I34 { return I34.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I34) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I34) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U34 bit pattern.
func (i I34) Unsigned() U34 { return U34.cast(U34(i)) }

// Clamp returns value saturated into the representable range of I34.
func (i I34) Clamp[Int Integer](value Int) I34 {
	if value < 0 {
		return I34(max(int64(value), -8589934592))
	}
	return I34(min(uint64(value), 0x1ffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 34 bits.
func (i I34) Clip(bits int) I34 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I34(uint64(i)&m^b) - I34(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I34) Bit(index int) I34 {
	if index < 0 {
		index = 34 + index
	}
	return (i >> I34(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I34) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 34 + index
	}
	bit := I34(1) << I34(index)
	*i = I34.cast((*i &^ bit) | ((I34(v) & 1) << I34(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I34) Bits(lo, hi int) I34 {
	p := 34
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I34((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I34(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I34) SetBits[Int Integer](lo, hi int, v Int) {
	p := 34
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I34((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I34.cast((*i &^ mask) | ((I34(v) << I34(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I34) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 34 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I34) At(lo int, hi ...int) Range[I34] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 34 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 34 + last
		}
	}
	return Range[I34]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 30}
}

// Byte returns the byte at index idx.
func (i I34) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I34) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 34 + lo
	}
	mask := I34(uint64(0xff) << lo)
	*i = I34.cast((*i &^ mask) | ((I34(v) << uint(lo)) & mask))
}

// U35 is an 35-bit unsigned integer.
type U35 uint64

// AsU35 returns a U35 representing v reduced to 35 bits.
func AsU35[Int Integer](v Int) U35 { return U35.cast(U35(v)) }

func (U35) nbits() int           { return 35 }
func (U35) width() (w [35]uint8) { return }
func (u U35) mask() U35          { return 0x7ffffffff }
func (u U35) cast() U35          { return u & u.mask() }

// Set assigns v reduced to 35 bits to u.
func (u *U35) Set[Int Integer](v Int) U35 { *u = U35(v).cast(); return *u }

// Add returns u+o reduced to 35 bits.
func (u U35) Add[Int Integer](o Int) U35 { return U35.cast(u + U35(o)) }

// Sub returns u-o reduced to 35 bits.
func (u U35) Sub[Int Integer](o Int) U35 { return U35.cast(u - U35(o)) }

// Inc returns u+1 reduced to 35 bits.
func (u U35) Inc() U35 { return U35.cast(u + 1) }

// Dec returns u-1 reduced to 35 bits.
func (u U35) Dec() U35 { return U35.cast(u - 1) }

// Mul returns u*o reduced to 35 bits.
func (u U35) Mul[Int Integer](o Int) U35 { return U35.cast(u * U35(o)) }

// Div returns u divided by o.
func (u U35) Div(o U35) U35 { return U35.cast(u / o) }

// Mod returns u modulo o.
func (u U35) Mod(o U35) U35 { return U35.cast(u % o) }

// And returns u&o reduced to 35 bits.
func (u U35) And[Int Integer](o Int) U35 { return U35.cast(u & U35(o)) }

// Or returns u|o reduced to 35 bits.
func (u U35) Or[Int Integer](o Int) U35 { return U35.cast(u | U35(o)) }

// Xor returns u^o reduced to 35 bits.
func (u U35) Xor[Int Integer](o Int) U35 { return U35.cast(u ^ U35(o)) }

// Shr returns u>>o reduced to 35 bits.
func (u U35) Shr[Int Integer](o Int) U35 { return U35.cast(u >> o) }

// Shl returns u<<o reduced to 35 bits.
func (u U35) Shl[Int Integer](o Int) U35 { return U35.cast(u << o) }

// Not returns bitwise complement of u reduced to 35 bits.
func (u U35) Not() U35 { return U35.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U35) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U35) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U35 value.
func (u U35) Signed() I35 { return I35.cast(I35(u)) }

// Clamp returns value saturated into the representable range of U35.
func (u U35) Clamp[Int Integer](value Int) U35 {
	return U35(min(uint64(max(value, 0)), 0x7ffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U35) Clip(bits int) U35 {
	m := U35(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U35) Bit(index int) U35 {
	if index < 0 {
		index = 35 + index
	}
	return (u >> U35(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U35) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 35 + index
	}
	bit := U35(1) << U35(index)
	*u = U35.cast((*u &^ bit) | ((U35(v) & 1) << U35(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U35) Bits(lo, hi int) U35 {
	p := 35
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U35((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U35(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U35) SetBits[Int Integer](lo, hi int, v Int) {
	p := 35
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U35((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U35.cast((*u &^ mask) | ((U35(v) << U35(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U35) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 35 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U35) At(lo int, hi ...int) Range[U35] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 35 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 35 + last
		}
	}
	return Range[U35]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 29}
}

// Byte returns the byte at index idx.
func (u U35) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U35) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 35 + lo
	}
	mask := U35(uint64(0xff) << lo)
	*u = U35.cast((*u &^ mask) | ((U35(v) << uint(lo)) & mask))
}

// I35 is an 35-bit signed integer in two's complement.
type I35 int64

// AsI35 returns a I35 representing v reduced to 35 bits.
func AsI35[Int Integer](v Int) I35 { return I35.cast(I35(v)) }

func (I35) nbits() int           { return 35 }
func (I35) width() (w [35]uint8) { return }
func (i I35) cast() I35          { return i << 29 >> 29 }

// Set assigns v reduced to 35 bits to u.
func (i *I35) Set[Int Integer](v Int) I35 { *i = I35(v).cast(); return *i }

// Add returns i+o reduced to 35 bits.
func (i I35) Add[Int Integer](o Int) I35 { return I35.cast(i + I35(o)) }

// Sub returns i-o reduced to 35 bits.
func (i I35) Sub[Int Integer](o Int) I35 { return I35.cast(i - I35(o)) }

// Inc returns i+1 reduced to 35 bits.
func (i I35) Inc() I35 { return I35.cast(i + 1) }

// Dec returns i-1 reduced to 35 bits.
func (i I35) Dec() I35 { return I35.cast(i - 1) }

// Mul returns i*o reduced to 35 bits.
func (i I35) Mul[Int Integer](o Int) I35 { return I35.cast(i * I35(o)) }

// Div returns i divided by o.
func (i I35) Div(o I35) I35 { return I35.cast(i / o) }

// Mod returns i modulo o.
func (i I35) Mod(o I35) I35 { return I35.cast(i % o) }

// And returns i&o reduced to 35 bits.
func (i I35) And[Int Integer](o Int) I35 { return I35.cast(i & I35(o)) }

// Or returns i|o reduced to 35 bits.
func (i I35) Or[Int Integer](o Int) I35 { return I35.cast(i | I35(o)) }

// Xor returns i^o reduced to 35 bits.
func (i I35) Xor[Int Integer](o Int) I35 { return I35.cast(i ^ I35(o)) }

// Shr returns i>>o reduced to 35 bits.
func (i I35) Shr[Int Integer](o Int) I35 { return I35.cast(i >> o) }

// Shl returns i<<o reduced to 35 bits.
func (i I35) Shl[Int Integer](o Int) I35 { return I35.cast(i << o) }

// Not returns bitwise complement of i reduced to 35 bits.
func (i I35) Not() I35 { return I35.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I35) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I35) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U35 bit pattern.
func (i I35) Unsigned() U35 { return U35.cast(U35(i)) }

// Clamp returns value saturated into the representable range of I35.
func (i I35) Clamp[Int Integer](value Int) I35 {
	if value < 0 {
		return I35(max(int64(value), -17179869184))
	}
	return I35(min(uint64(value), 0x3ffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 35 bits.
func (i I35) Clip(bits int) I35 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I35(uint64(i)&m^b) - I35(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I35) Bit(index int) I35 {
	if index < 0 {
		index = 35 + index
	}
	return (i >> I35(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I35) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 35 + index
	}
	bit := I35(1) << I35(index)
	*i = I35.cast((*i &^ bit) | ((I35(v) & 1) << I35(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I35) Bits(lo, hi int) I35 {
	p := 35
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I35((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I35(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I35) SetBits[Int Integer](lo, hi int, v Int) {
	p := 35
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I35((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I35.cast((*i &^ mask) | ((I35(v) << I35(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I35) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 35 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I35) At(lo int, hi ...int) Range[I35] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 35 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 35 + last
		}
	}
	return Range[I35]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 29}
}

// Byte returns the byte at index idx.
func (i I35) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I35) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 35 + lo
	}
	mask := I35(uint64(0xff) << lo)
	*i = I35.cast((*i &^ mask) | ((I35(v) << uint(lo)) & mask))
}

// U36 is an 36-bit unsigned integer.
type U36 uint64

// AsU36 returns a U36 representing v reduced to 36 bits.
func AsU36[Int Integer](v Int) U36 { return U36.cast(U36(v)) }

func (U36) nbits() int           { return 36 }
func (U36) width() (w [36]uint8) { return }
func (u U36) mask() U36          { return 0xfffffffff }
func (u U36) cast() U36          { return u & u.mask() }

// Set assigns v reduced to 36 bits to u.
func (u *U36) Set[Int Integer](v Int) U36 { *u = U36(v).cast(); return *u }

// Add returns u+o reduced to 36 bits.
func (u U36) Add[Int Integer](o Int) U36 { return U36.cast(u + U36(o)) }

// Sub returns u-o reduced to 36 bits.
func (u U36) Sub[Int Integer](o Int) U36 { return U36.cast(u - U36(o)) }

// Inc returns u+1 reduced to 36 bits.
func (u U36) Inc() U36 { return U36.cast(u + 1) }

// Dec returns u-1 reduced to 36 bits.
func (u U36) Dec() U36 { return U36.cast(u - 1) }

// Mul returns u*o reduced to 36 bits.
func (u U36) Mul[Int Integer](o Int) U36 { return U36.cast(u * U36(o)) }

// Div returns u divided by o.
func (u U36) Div(o U36) U36 { return U36.cast(u / o) }

// Mod returns u modulo o.
func (u U36) Mod(o U36) U36 { return U36.cast(u % o) }

// And returns u&o reduced to 36 bits.
func (u U36) And[Int Integer](o Int) U36 { return U36.cast(u & U36(o)) }

// Or returns u|o reduced to 36 bits.
func (u U36) Or[Int Integer](o Int) U36 { return U36.cast(u | U36(o)) }

// Xor returns u^o reduced to 36 bits.
func (u U36) Xor[Int Integer](o Int) U36 { return U36.cast(u ^ U36(o)) }

// Shr returns u>>o reduced to 36 bits.
func (u U36) Shr[Int Integer](o Int) U36 { return U36.cast(u >> o) }

// Shl returns u<<o reduced to 36 bits.
func (u U36) Shl[Int Integer](o Int) U36 { return U36.cast(u << o) }

// Not returns bitwise complement of u reduced to 36 bits.
func (u U36) Not() U36 { return U36.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U36) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U36) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U36 value.
func (u U36) Signed() I36 { return I36.cast(I36(u)) }

// Clamp returns value saturated into the representable range of U36.
func (u U36) Clamp[Int Integer](value Int) U36 {
	return U36(min(uint64(max(value, 0)), 0xfffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U36) Clip(bits int) U36 {
	m := U36(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U36) Bit(index int) U36 {
	if index < 0 {
		index = 36 + index
	}
	return (u >> U36(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U36) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 36 + index
	}
	bit := U36(1) << U36(index)
	*u = U36.cast((*u &^ bit) | ((U36(v) & 1) << U36(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U36) Bits(lo, hi int) U36 {
	p := 36
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U36((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U36(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U36) SetBits[Int Integer](lo, hi int, v Int) {
	p := 36
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U36((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U36.cast((*u &^ mask) | ((U36(v) << U36(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U36) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 36 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U36) At(lo int, hi ...int) Range[U36] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 36 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 36 + last
		}
	}
	return Range[U36]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 28}
}

// Byte returns the byte at index idx.
func (u U36) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U36) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 36 + lo
	}
	mask := U36(uint64(0xff) << lo)
	*u = U36.cast((*u &^ mask) | ((U36(v) << uint(lo)) & mask))
}

// I36 is an 36-bit signed integer in two's complement.
type I36 int64

// AsI36 returns a I36 representing v reduced to 36 bits.
func AsI36[Int Integer](v Int) I36 { return I36.cast(I36(v)) }

func (I36) nbits() int           { return 36 }
func (I36) width() (w [36]uint8) { return }
func (i I36) cast() I36          { return i << 28 >> 28 }

// Set assigns v reduced to 36 bits to u.
func (i *I36) Set[Int Integer](v Int) I36 { *i = I36(v).cast(); return *i }

// Add returns i+o reduced to 36 bits.
func (i I36) Add[Int Integer](o Int) I36 { return I36.cast(i + I36(o)) }

// Sub returns i-o reduced to 36 bits.
func (i I36) Sub[Int Integer](o Int) I36 { return I36.cast(i - I36(o)) }

// Inc returns i+1 reduced to 36 bits.
func (i I36) Inc() I36 { return I36.cast(i + 1) }

// Dec returns i-1 reduced to 36 bits.
func (i I36) Dec() I36 { return I36.cast(i - 1) }

// Mul returns i*o reduced to 36 bits.
func (i I36) Mul[Int Integer](o Int) I36 { return I36.cast(i * I36(o)) }

// Div returns i divided by o.
func (i I36) Div(o I36) I36 { return I36.cast(i / o) }

// Mod returns i modulo o.
func (i I36) Mod(o I36) I36 { return I36.cast(i % o) }

// And returns i&o reduced to 36 bits.
func (i I36) And[Int Integer](o Int) I36 { return I36.cast(i & I36(o)) }

// Or returns i|o reduced to 36 bits.
func (i I36) Or[Int Integer](o Int) I36 { return I36.cast(i | I36(o)) }

// Xor returns i^o reduced to 36 bits.
func (i I36) Xor[Int Integer](o Int) I36 { return I36.cast(i ^ I36(o)) }

// Shr returns i>>o reduced to 36 bits.
func (i I36) Shr[Int Integer](o Int) I36 { return I36.cast(i >> o) }

// Shl returns i<<o reduced to 36 bits.
func (i I36) Shl[Int Integer](o Int) I36 { return I36.cast(i << o) }

// Not returns bitwise complement of i reduced to 36 bits.
func (i I36) Not() I36 { return I36.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I36) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I36) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U36 bit pattern.
func (i I36) Unsigned() U36 { return U36.cast(U36(i)) }

// Clamp returns value saturated into the representable range of I36.
func (i I36) Clamp[Int Integer](value Int) I36 {
	if value < 0 {
		return I36(max(int64(value), -34359738368))
	}
	return I36(min(uint64(value), 0x7ffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 36 bits.
func (i I36) Clip(bits int) I36 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I36(uint64(i)&m^b) - I36(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I36) Bit(index int) I36 {
	if index < 0 {
		index = 36 + index
	}
	return (i >> I36(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I36) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 36 + index
	}
	bit := I36(1) << I36(index)
	*i = I36.cast((*i &^ bit) | ((I36(v) & 1) << I36(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I36) Bits(lo, hi int) I36 {
	p := 36
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I36((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I36(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I36) SetBits[Int Integer](lo, hi int, v Int) {
	p := 36
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I36((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I36.cast((*i &^ mask) | ((I36(v) << I36(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I36) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 36 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I36) At(lo int, hi ...int) Range[I36] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 36 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 36 + last
		}
	}
	return Range[I36]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 28}
}

// Byte returns the byte at index idx.
func (i I36) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I36) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 36 + lo
	}
	mask := I36(uint64(0xff) << lo)
	*i = I36.cast((*i &^ mask) | ((I36(v) << uint(lo)) & mask))
}

// U37 is an 37-bit unsigned integer.
type U37 uint64

// AsU37 returns a U37 representing v reduced to 37 bits.
func AsU37[Int Integer](v Int) U37 { return U37.cast(U37(v)) }

func (U37) nbits() int           { return 37 }
func (U37) width() (w [37]uint8) { return }
func (u U37) mask() U37          { return 0x1fffffffff }
func (u U37) cast() U37          { return u & u.mask() }

// Set assigns v reduced to 37 bits to u.
func (u *U37) Set[Int Integer](v Int) U37 { *u = U37(v).cast(); return *u }

// Add returns u+o reduced to 37 bits.
func (u U37) Add[Int Integer](o Int) U37 { return U37.cast(u + U37(o)) }

// Sub returns u-o reduced to 37 bits.
func (u U37) Sub[Int Integer](o Int) U37 { return U37.cast(u - U37(o)) }

// Inc returns u+1 reduced to 37 bits.
func (u U37) Inc() U37 { return U37.cast(u + 1) }

// Dec returns u-1 reduced to 37 bits.
func (u U37) Dec() U37 { return U37.cast(u - 1) }

// Mul returns u*o reduced to 37 bits.
func (u U37) Mul[Int Integer](o Int) U37 { return U37.cast(u * U37(o)) }

// Div returns u divided by o.
func (u U37) Div(o U37) U37 { return U37.cast(u / o) }

// Mod returns u modulo o.
func (u U37) Mod(o U37) U37 { return U37.cast(u % o) }

// And returns u&o reduced to 37 bits.
func (u U37) And[Int Integer](o Int) U37 { return U37.cast(u & U37(o)) }

// Or returns u|o reduced to 37 bits.
func (u U37) Or[Int Integer](o Int) U37 { return U37.cast(u | U37(o)) }

// Xor returns u^o reduced to 37 bits.
func (u U37) Xor[Int Integer](o Int) U37 { return U37.cast(u ^ U37(o)) }

// Shr returns u>>o reduced to 37 bits.
func (u U37) Shr[Int Integer](o Int) U37 { return U37.cast(u >> o) }

// Shl returns u<<o reduced to 37 bits.
func (u U37) Shl[Int Integer](o Int) U37 { return U37.cast(u << o) }

// Not returns bitwise complement of u reduced to 37 bits.
func (u U37) Not() U37 { return U37.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U37) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U37) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U37 value.
func (u U37) Signed() I37 { return I37.cast(I37(u)) }

// Clamp returns value saturated into the representable range of U37.
func (u U37) Clamp[Int Integer](value Int) U37 {
	return U37(min(uint64(max(value, 0)), 0x1fffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U37) Clip(bits int) U37 {
	m := U37(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U37) Bit(index int) U37 {
	if index < 0 {
		index = 37 + index
	}
	return (u >> U37(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U37) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 37 + index
	}
	bit := U37(1) << U37(index)
	*u = U37.cast((*u &^ bit) | ((U37(v) & 1) << U37(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U37) Bits(lo, hi int) U37 {
	p := 37
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U37((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U37(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U37) SetBits[Int Integer](lo, hi int, v Int) {
	p := 37
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U37((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U37.cast((*u &^ mask) | ((U37(v) << U37(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U37) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 37 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U37) At(lo int, hi ...int) Range[U37] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 37 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 37 + last
		}
	}
	return Range[U37]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 27}
}

// Byte returns the byte at index idx.
func (u U37) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U37) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 37 + lo
	}
	mask := U37(uint64(0xff) << lo)
	*u = U37.cast((*u &^ mask) | ((U37(v) << uint(lo)) & mask))
}

// I37 is an 37-bit signed integer in two's complement.
type I37 int64

// AsI37 returns a I37 representing v reduced to 37 bits.
func AsI37[Int Integer](v Int) I37 { return I37.cast(I37(v)) }

func (I37) nbits() int           { return 37 }
func (I37) width() (w [37]uint8) { return }
func (i I37) cast() I37          { return i << 27 >> 27 }

// Set assigns v reduced to 37 bits to u.
func (i *I37) Set[Int Integer](v Int) I37 { *i = I37(v).cast(); return *i }

// Add returns i+o reduced to 37 bits.
func (i I37) Add[Int Integer](o Int) I37 { return I37.cast(i + I37(o)) }

// Sub returns i-o reduced to 37 bits.
func (i I37) Sub[Int Integer](o Int) I37 { return I37.cast(i - I37(o)) }

// Inc returns i+1 reduced to 37 bits.
func (i I37) Inc() I37 { return I37.cast(i + 1) }

// Dec returns i-1 reduced to 37 bits.
func (i I37) Dec() I37 { return I37.cast(i - 1) }

// Mul returns i*o reduced to 37 bits.
func (i I37) Mul[Int Integer](o Int) I37 { return I37.cast(i * I37(o)) }

// Div returns i divided by o.
func (i I37) Div(o I37) I37 { return I37.cast(i / o) }

// Mod returns i modulo o.
func (i I37) Mod(o I37) I37 { return I37.cast(i % o) }

// And returns i&o reduced to 37 bits.
func (i I37) And[Int Integer](o Int) I37 { return I37.cast(i & I37(o)) }

// Or returns i|o reduced to 37 bits.
func (i I37) Or[Int Integer](o Int) I37 { return I37.cast(i | I37(o)) }

// Xor returns i^o reduced to 37 bits.
func (i I37) Xor[Int Integer](o Int) I37 { return I37.cast(i ^ I37(o)) }

// Shr returns i>>o reduced to 37 bits.
func (i I37) Shr[Int Integer](o Int) I37 { return I37.cast(i >> o) }

// Shl returns i<<o reduced to 37 bits.
func (i I37) Shl[Int Integer](o Int) I37 { return I37.cast(i << o) }

// Not returns bitwise complement of i reduced to 37 bits.
func (i I37) Not() I37 { return I37.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I37) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I37) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U37 bit pattern.
func (i I37) Unsigned() U37 { return U37.cast(U37(i)) }

// Clamp returns value saturated into the representable range of I37.
func (i I37) Clamp[Int Integer](value Int) I37 {
	if value < 0 {
		return I37(max(int64(value), -68719476736))
	}
	return I37(min(uint64(value), 0xfffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 37 bits.
func (i I37) Clip(bits int) I37 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I37(uint64(i)&m^b) - I37(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I37) Bit(index int) I37 {
	if index < 0 {
		index = 37 + index
	}
	return (i >> I37(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I37) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 37 + index
	}
	bit := I37(1) << I37(index)
	*i = I37.cast((*i &^ bit) | ((I37(v) & 1) << I37(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I37) Bits(lo, hi int) I37 {
	p := 37
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I37((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I37(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I37) SetBits[Int Integer](lo, hi int, v Int) {
	p := 37
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I37((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I37.cast((*i &^ mask) | ((I37(v) << I37(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I37) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 37 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I37) At(lo int, hi ...int) Range[I37] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 37 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 37 + last
		}
	}
	return Range[I37]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 27}
}

// Byte returns the byte at index idx.
func (i I37) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I37) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 37 + lo
	}
	mask := I37(uint64(0xff) << lo)
	*i = I37.cast((*i &^ mask) | ((I37(v) << uint(lo)) & mask))
}

// U38 is an 38-bit unsigned integer.
type U38 uint64

// AsU38 returns a U38 representing v reduced to 38 bits.
func AsU38[Int Integer](v Int) U38 { return U38.cast(U38(v)) }

func (U38) nbits() int           { return 38 }
func (U38) width() (w [38]uint8) { return }
func (u U38) mask() U38          { return 0x3fffffffff }
func (u U38) cast() U38          { return u & u.mask() }

// Set assigns v reduced to 38 bits to u.
func (u *U38) Set[Int Integer](v Int) U38 { *u = U38(v).cast(); return *u }

// Add returns u+o reduced to 38 bits.
func (u U38) Add[Int Integer](o Int) U38 { return U38.cast(u + U38(o)) }

// Sub returns u-o reduced to 38 bits.
func (u U38) Sub[Int Integer](o Int) U38 { return U38.cast(u - U38(o)) }

// Inc returns u+1 reduced to 38 bits.
func (u U38) Inc() U38 { return U38.cast(u + 1) }

// Dec returns u-1 reduced to 38 bits.
func (u U38) Dec() U38 { return U38.cast(u - 1) }

// Mul returns u*o reduced to 38 bits.
func (u U38) Mul[Int Integer](o Int) U38 { return U38.cast(u * U38(o)) }

// Div returns u divided by o.
func (u U38) Div(o U38) U38 { return U38.cast(u / o) }

// Mod returns u modulo o.
func (u U38) Mod(o U38) U38 { return U38.cast(u % o) }

// And returns u&o reduced to 38 bits.
func (u U38) And[Int Integer](o Int) U38 { return U38.cast(u & U38(o)) }

// Or returns u|o reduced to 38 bits.
func (u U38) Or[Int Integer](o Int) U38 { return U38.cast(u | U38(o)) }

// Xor returns u^o reduced to 38 bits.
func (u U38) Xor[Int Integer](o Int) U38 { return U38.cast(u ^ U38(o)) }

// Shr returns u>>o reduced to 38 bits.
func (u U38) Shr[Int Integer](o Int) U38 { return U38.cast(u >> o) }

// Shl returns u<<o reduced to 38 bits.
func (u U38) Shl[Int Integer](o Int) U38 { return U38.cast(u << o) }

// Not returns bitwise complement of u reduced to 38 bits.
func (u U38) Not() U38 { return U38.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U38) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U38) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U38 value.
func (u U38) Signed() I38 { return I38.cast(I38(u)) }

// Clamp returns value saturated into the representable range of U38.
func (u U38) Clamp[Int Integer](value Int) U38 {
	return U38(min(uint64(max(value, 0)), 0x3fffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U38) Clip(bits int) U38 {
	m := U38(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U38) Bit(index int) U38 {
	if index < 0 {
		index = 38 + index
	}
	return (u >> U38(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U38) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 38 + index
	}
	bit := U38(1) << U38(index)
	*u = U38.cast((*u &^ bit) | ((U38(v) & 1) << U38(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U38) Bits(lo, hi int) U38 {
	p := 38
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U38((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U38(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U38) SetBits[Int Integer](lo, hi int, v Int) {
	p := 38
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U38((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U38.cast((*u &^ mask) | ((U38(v) << U38(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U38) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 38 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U38) At(lo int, hi ...int) Range[U38] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 38 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 38 + last
		}
	}
	return Range[U38]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 26}
}

// Byte returns the byte at index idx.
func (u U38) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U38) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 38 + lo
	}
	mask := U38(uint64(0xff) << lo)
	*u = U38.cast((*u &^ mask) | ((U38(v) << uint(lo)) & mask))
}

// I38 is an 38-bit signed integer in two's complement.
type I38 int64

// AsI38 returns a I38 representing v reduced to 38 bits.
func AsI38[Int Integer](v Int) I38 { return I38.cast(I38(v)) }

func (I38) nbits() int           { return 38 }
func (I38) width() (w [38]uint8) { return }
func (i I38) cast() I38          { return i << 26 >> 26 }

// Set assigns v reduced to 38 bits to u.
func (i *I38) Set[Int Integer](v Int) I38 { *i = I38(v).cast(); return *i }

// Add returns i+o reduced to 38 bits.
func (i I38) Add[Int Integer](o Int) I38 { return I38.cast(i + I38(o)) }

// Sub returns i-o reduced to 38 bits.
func (i I38) Sub[Int Integer](o Int) I38 { return I38.cast(i - I38(o)) }

// Inc returns i+1 reduced to 38 bits.
func (i I38) Inc() I38 { return I38.cast(i + 1) }

// Dec returns i-1 reduced to 38 bits.
func (i I38) Dec() I38 { return I38.cast(i - 1) }

// Mul returns i*o reduced to 38 bits.
func (i I38) Mul[Int Integer](o Int) I38 { return I38.cast(i * I38(o)) }

// Div returns i divided by o.
func (i I38) Div(o I38) I38 { return I38.cast(i / o) }

// Mod returns i modulo o.
func (i I38) Mod(o I38) I38 { return I38.cast(i % o) }

// And returns i&o reduced to 38 bits.
func (i I38) And[Int Integer](o Int) I38 { return I38.cast(i & I38(o)) }

// Or returns i|o reduced to 38 bits.
func (i I38) Or[Int Integer](o Int) I38 { return I38.cast(i | I38(o)) }

// Xor returns i^o reduced to 38 bits.
func (i I38) Xor[Int Integer](o Int) I38 { return I38.cast(i ^ I38(o)) }

// Shr returns i>>o reduced to 38 bits.
func (i I38) Shr[Int Integer](o Int) I38 { return I38.cast(i >> o) }

// Shl returns i<<o reduced to 38 bits.
func (i I38) Shl[Int Integer](o Int) I38 { return I38.cast(i << o) }

// Not returns bitwise complement of i reduced to 38 bits.
func (i I38) Not() I38 { return I38.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I38) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I38) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U38 bit pattern.
func (i I38) Unsigned() U38 { return U38.cast(U38(i)) }

// Clamp returns value saturated into the representable range of I38.
func (i I38) Clamp[Int Integer](value Int) I38 {
	if value < 0 {
		return I38(max(int64(value), -137438953472))
	}
	return I38(min(uint64(value), 0x1fffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 38 bits.
func (i I38) Clip(bits int) I38 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I38(uint64(i)&m^b) - I38(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I38) Bit(index int) I38 {
	if index < 0 {
		index = 38 + index
	}
	return (i >> I38(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I38) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 38 + index
	}
	bit := I38(1) << I38(index)
	*i = I38.cast((*i &^ bit) | ((I38(v) & 1) << I38(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I38) Bits(lo, hi int) I38 {
	p := 38
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I38((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I38(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I38) SetBits[Int Integer](lo, hi int, v Int) {
	p := 38
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I38((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I38.cast((*i &^ mask) | ((I38(v) << I38(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I38) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 38 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I38) At(lo int, hi ...int) Range[I38] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 38 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 38 + last
		}
	}
	return Range[I38]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 26}
}

// Byte returns the byte at index idx.
func (i I38) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I38) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 38 + lo
	}
	mask := I38(uint64(0xff) << lo)
	*i = I38.cast((*i &^ mask) | ((I38(v) << uint(lo)) & mask))
}

// U39 is an 39-bit unsigned integer.
type U39 uint64

// AsU39 returns a U39 representing v reduced to 39 bits.
func AsU39[Int Integer](v Int) U39 { return U39.cast(U39(v)) }

func (U39) nbits() int           { return 39 }
func (U39) width() (w [39]uint8) { return }
func (u U39) mask() U39          { return 0x7fffffffff }
func (u U39) cast() U39          { return u & u.mask() }

// Set assigns v reduced to 39 bits to u.
func (u *U39) Set[Int Integer](v Int) U39 { *u = U39(v).cast(); return *u }

// Add returns u+o reduced to 39 bits.
func (u U39) Add[Int Integer](o Int) U39 { return U39.cast(u + U39(o)) }

// Sub returns u-o reduced to 39 bits.
func (u U39) Sub[Int Integer](o Int) U39 { return U39.cast(u - U39(o)) }

// Inc returns u+1 reduced to 39 bits.
func (u U39) Inc() U39 { return U39.cast(u + 1) }

// Dec returns u-1 reduced to 39 bits.
func (u U39) Dec() U39 { return U39.cast(u - 1) }

// Mul returns u*o reduced to 39 bits.
func (u U39) Mul[Int Integer](o Int) U39 { return U39.cast(u * U39(o)) }

// Div returns u divided by o.
func (u U39) Div(o U39) U39 { return U39.cast(u / o) }

// Mod returns u modulo o.
func (u U39) Mod(o U39) U39 { return U39.cast(u % o) }

// And returns u&o reduced to 39 bits.
func (u U39) And[Int Integer](o Int) U39 { return U39.cast(u & U39(o)) }

// Or returns u|o reduced to 39 bits.
func (u U39) Or[Int Integer](o Int) U39 { return U39.cast(u | U39(o)) }

// Xor returns u^o reduced to 39 bits.
func (u U39) Xor[Int Integer](o Int) U39 { return U39.cast(u ^ U39(o)) }

// Shr returns u>>o reduced to 39 bits.
func (u U39) Shr[Int Integer](o Int) U39 { return U39.cast(u >> o) }

// Shl returns u<<o reduced to 39 bits.
func (u U39) Shl[Int Integer](o Int) U39 { return U39.cast(u << o) }

// Not returns bitwise complement of u reduced to 39 bits.
func (u U39) Not() U39 { return U39.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U39) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U39) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U39 value.
func (u U39) Signed() I39 { return I39.cast(I39(u)) }

// Clamp returns value saturated into the representable range of U39.
func (u U39) Clamp[Int Integer](value Int) U39 {
	return U39(min(uint64(max(value, 0)), 0x7fffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U39) Clip(bits int) U39 {
	m := U39(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U39) Bit(index int) U39 {
	if index < 0 {
		index = 39 + index
	}
	return (u >> U39(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U39) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 39 + index
	}
	bit := U39(1) << U39(index)
	*u = U39.cast((*u &^ bit) | ((U39(v) & 1) << U39(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U39) Bits(lo, hi int) U39 {
	p := 39
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U39((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U39(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U39) SetBits[Int Integer](lo, hi int, v Int) {
	p := 39
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U39((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U39.cast((*u &^ mask) | ((U39(v) << U39(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U39) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 39 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U39) At(lo int, hi ...int) Range[U39] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 39 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 39 + last
		}
	}
	return Range[U39]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 25}
}

// Byte returns the byte at index idx.
func (u U39) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U39) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 39 + lo
	}
	mask := U39(uint64(0xff) << lo)
	*u = U39.cast((*u &^ mask) | ((U39(v) << uint(lo)) & mask))
}

// I39 is an 39-bit signed integer in two's complement.
type I39 int64

// AsI39 returns a I39 representing v reduced to 39 bits.
func AsI39[Int Integer](v Int) I39 { return I39.cast(I39(v)) }

func (I39) nbits() int           { return 39 }
func (I39) width() (w [39]uint8) { return }
func (i I39) cast() I39          { return i << 25 >> 25 }

// Set assigns v reduced to 39 bits to u.
func (i *I39) Set[Int Integer](v Int) I39 { *i = I39(v).cast(); return *i }

// Add returns i+o reduced to 39 bits.
func (i I39) Add[Int Integer](o Int) I39 { return I39.cast(i + I39(o)) }

// Sub returns i-o reduced to 39 bits.
func (i I39) Sub[Int Integer](o Int) I39 { return I39.cast(i - I39(o)) }

// Inc returns i+1 reduced to 39 bits.
func (i I39) Inc() I39 { return I39.cast(i + 1) }

// Dec returns i-1 reduced to 39 bits.
func (i I39) Dec() I39 { return I39.cast(i - 1) }

// Mul returns i*o reduced to 39 bits.
func (i I39) Mul[Int Integer](o Int) I39 { return I39.cast(i * I39(o)) }

// Div returns i divided by o.
func (i I39) Div(o I39) I39 { return I39.cast(i / o) }

// Mod returns i modulo o.
func (i I39) Mod(o I39) I39 { return I39.cast(i % o) }

// And returns i&o reduced to 39 bits.
func (i I39) And[Int Integer](o Int) I39 { return I39.cast(i & I39(o)) }

// Or returns i|o reduced to 39 bits.
func (i I39) Or[Int Integer](o Int) I39 { return I39.cast(i | I39(o)) }

// Xor returns i^o reduced to 39 bits.
func (i I39) Xor[Int Integer](o Int) I39 { return I39.cast(i ^ I39(o)) }

// Shr returns i>>o reduced to 39 bits.
func (i I39) Shr[Int Integer](o Int) I39 { return I39.cast(i >> o) }

// Shl returns i<<o reduced to 39 bits.
func (i I39) Shl[Int Integer](o Int) I39 { return I39.cast(i << o) }

// Not returns bitwise complement of i reduced to 39 bits.
func (i I39) Not() I39 { return I39.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I39) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I39) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U39 bit pattern.
func (i I39) Unsigned() U39 { return U39.cast(U39(i)) }

// Clamp returns value saturated into the representable range of I39.
func (i I39) Clamp[Int Integer](value Int) I39 {
	if value < 0 {
		return I39(max(int64(value), -274877906944))
	}
	return I39(min(uint64(value), 0x3fffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 39 bits.
func (i I39) Clip(bits int) I39 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I39(uint64(i)&m^b) - I39(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I39) Bit(index int) I39 {
	if index < 0 {
		index = 39 + index
	}
	return (i >> I39(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I39) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 39 + index
	}
	bit := I39(1) << I39(index)
	*i = I39.cast((*i &^ bit) | ((I39(v) & 1) << I39(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I39) Bits(lo, hi int) I39 {
	p := 39
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I39((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I39(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I39) SetBits[Int Integer](lo, hi int, v Int) {
	p := 39
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I39((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I39.cast((*i &^ mask) | ((I39(v) << I39(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I39) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 39 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I39) At(lo int, hi ...int) Range[I39] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 39 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 39 + last
		}
	}
	return Range[I39]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 25}
}

// Byte returns the byte at index idx.
func (i I39) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I39) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 39 + lo
	}
	mask := I39(uint64(0xff) << lo)
	*i = I39.cast((*i &^ mask) | ((I39(v) << uint(lo)) & mask))
}

// U40 is an 40-bit unsigned integer.
type U40 uint64

// AsU40 returns a U40 representing v reduced to 40 bits.
func AsU40[Int Integer](v Int) U40 { return U40.cast(U40(v)) }

func (U40) nbits() int           { return 40 }
func (U40) width() (w [40]uint8) { return }
func (u U40) mask() U40          { return 0xffffffffff }
func (u U40) cast() U40          { return u & u.mask() }

// Set assigns v reduced to 40 bits to u.
func (u *U40) Set[Int Integer](v Int) U40 { *u = U40(v).cast(); return *u }

// Add returns u+o reduced to 40 bits.
func (u U40) Add[Int Integer](o Int) U40 { return U40.cast(u + U40(o)) }

// Sub returns u-o reduced to 40 bits.
func (u U40) Sub[Int Integer](o Int) U40 { return U40.cast(u - U40(o)) }

// Inc returns u+1 reduced to 40 bits.
func (u U40) Inc() U40 { return U40.cast(u + 1) }

// Dec returns u-1 reduced to 40 bits.
func (u U40) Dec() U40 { return U40.cast(u - 1) }

// Mul returns u*o reduced to 40 bits.
func (u U40) Mul[Int Integer](o Int) U40 { return U40.cast(u * U40(o)) }

// Div returns u divided by o.
func (u U40) Div(o U40) U40 { return U40.cast(u / o) }

// Mod returns u modulo o.
func (u U40) Mod(o U40) U40 { return U40.cast(u % o) }

// And returns u&o reduced to 40 bits.
func (u U40) And[Int Integer](o Int) U40 { return U40.cast(u & U40(o)) }

// Or returns u|o reduced to 40 bits.
func (u U40) Or[Int Integer](o Int) U40 { return U40.cast(u | U40(o)) }

// Xor returns u^o reduced to 40 bits.
func (u U40) Xor[Int Integer](o Int) U40 { return U40.cast(u ^ U40(o)) }

// Shr returns u>>o reduced to 40 bits.
func (u U40) Shr[Int Integer](o Int) U40 { return U40.cast(u >> o) }

// Shl returns u<<o reduced to 40 bits.
func (u U40) Shl[Int Integer](o Int) U40 { return U40.cast(u << o) }

// Not returns bitwise complement of u reduced to 40 bits.
func (u U40) Not() U40 { return U40.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U40) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U40) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U40 value.
func (u U40) Signed() I40 { return I40.cast(I40(u)) }

// Clamp returns value saturated into the representable range of U40.
func (u U40) Clamp[Int Integer](value Int) U40 {
	return U40(min(uint64(max(value, 0)), 0xffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U40) Clip(bits int) U40 {
	m := U40(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U40) Bit(index int) U40 {
	if index < 0 {
		index = 40 + index
	}
	return (u >> U40(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U40) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 40 + index
	}
	bit := U40(1) << U40(index)
	*u = U40.cast((*u &^ bit) | ((U40(v) & 1) << U40(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U40) Bits(lo, hi int) U40 {
	p := 40
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U40((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U40(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U40) SetBits[Int Integer](lo, hi int, v Int) {
	p := 40
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U40((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U40.cast((*u &^ mask) | ((U40(v) << U40(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U40) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 40 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U40) At(lo int, hi ...int) Range[U40] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 40 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 40 + last
		}
	}
	return Range[U40]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 24}
}

// Byte returns the byte at index idx.
func (u U40) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U40) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 40 + lo
	}
	mask := U40(uint64(0xff) << lo)
	*u = U40.cast((*u &^ mask) | ((U40(v) << uint(lo)) & mask))
}

// I40 is an 40-bit signed integer in two's complement.
type I40 int64

// AsI40 returns a I40 representing v reduced to 40 bits.
func AsI40[Int Integer](v Int) I40 { return I40.cast(I40(v)) }

func (I40) nbits() int           { return 40 }
func (I40) width() (w [40]uint8) { return }
func (i I40) cast() I40          { return i << 24 >> 24 }

// Set assigns v reduced to 40 bits to u.
func (i *I40) Set[Int Integer](v Int) I40 { *i = I40(v).cast(); return *i }

// Add returns i+o reduced to 40 bits.
func (i I40) Add[Int Integer](o Int) I40 { return I40.cast(i + I40(o)) }

// Sub returns i-o reduced to 40 bits.
func (i I40) Sub[Int Integer](o Int) I40 { return I40.cast(i - I40(o)) }

// Inc returns i+1 reduced to 40 bits.
func (i I40) Inc() I40 { return I40.cast(i + 1) }

// Dec returns i-1 reduced to 40 bits.
func (i I40) Dec() I40 { return I40.cast(i - 1) }

// Mul returns i*o reduced to 40 bits.
func (i I40) Mul[Int Integer](o Int) I40 { return I40.cast(i * I40(o)) }

// Div returns i divided by o.
func (i I40) Div(o I40) I40 { return I40.cast(i / o) }

// Mod returns i modulo o.
func (i I40) Mod(o I40) I40 { return I40.cast(i % o) }

// And returns i&o reduced to 40 bits.
func (i I40) And[Int Integer](o Int) I40 { return I40.cast(i & I40(o)) }

// Or returns i|o reduced to 40 bits.
func (i I40) Or[Int Integer](o Int) I40 { return I40.cast(i | I40(o)) }

// Xor returns i^o reduced to 40 bits.
func (i I40) Xor[Int Integer](o Int) I40 { return I40.cast(i ^ I40(o)) }

// Shr returns i>>o reduced to 40 bits.
func (i I40) Shr[Int Integer](o Int) I40 { return I40.cast(i >> o) }

// Shl returns i<<o reduced to 40 bits.
func (i I40) Shl[Int Integer](o Int) I40 { return I40.cast(i << o) }

// Not returns bitwise complement of i reduced to 40 bits.
func (i I40) Not() I40 { return I40.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I40) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I40) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U40 bit pattern.
func (i I40) Unsigned() U40 { return U40.cast(U40(i)) }

// Clamp returns value saturated into the representable range of I40.
func (i I40) Clamp[Int Integer](value Int) I40 {
	if value < 0 {
		return I40(max(int64(value), -549755813888))
	}
	return I40(min(uint64(value), 0x7fffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 40 bits.
func (i I40) Clip(bits int) I40 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I40(uint64(i)&m^b) - I40(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I40) Bit(index int) I40 {
	if index < 0 {
		index = 40 + index
	}
	return (i >> I40(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I40) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 40 + index
	}
	bit := I40(1) << I40(index)
	*i = I40.cast((*i &^ bit) | ((I40(v) & 1) << I40(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I40) Bits(lo, hi int) I40 {
	p := 40
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I40((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I40(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I40) SetBits[Int Integer](lo, hi int, v Int) {
	p := 40
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I40((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I40.cast((*i &^ mask) | ((I40(v) << I40(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I40) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 40 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I40) At(lo int, hi ...int) Range[I40] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 40 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 40 + last
		}
	}
	return Range[I40]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 24}
}

// Byte returns the byte at index idx.
func (i I40) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I40) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 40 + lo
	}
	mask := I40(uint64(0xff) << lo)
	*i = I40.cast((*i &^ mask) | ((I40(v) << uint(lo)) & mask))
}

// U41 is an 41-bit unsigned integer.
type U41 uint64

// AsU41 returns a U41 representing v reduced to 41 bits.
func AsU41[Int Integer](v Int) U41 { return U41.cast(U41(v)) }

func (U41) nbits() int           { return 41 }
func (U41) width() (w [41]uint8) { return }
func (u U41) mask() U41          { return 0x1ffffffffff }
func (u U41) cast() U41          { return u & u.mask() }

// Set assigns v reduced to 41 bits to u.
func (u *U41) Set[Int Integer](v Int) U41 { *u = U41(v).cast(); return *u }

// Add returns u+o reduced to 41 bits.
func (u U41) Add[Int Integer](o Int) U41 { return U41.cast(u + U41(o)) }

// Sub returns u-o reduced to 41 bits.
func (u U41) Sub[Int Integer](o Int) U41 { return U41.cast(u - U41(o)) }

// Inc returns u+1 reduced to 41 bits.
func (u U41) Inc() U41 { return U41.cast(u + 1) }

// Dec returns u-1 reduced to 41 bits.
func (u U41) Dec() U41 { return U41.cast(u - 1) }

// Mul returns u*o reduced to 41 bits.
func (u U41) Mul[Int Integer](o Int) U41 { return U41.cast(u * U41(o)) }

// Div returns u divided by o.
func (u U41) Div(o U41) U41 { return U41.cast(u / o) }

// Mod returns u modulo o.
func (u U41) Mod(o U41) U41 { return U41.cast(u % o) }

// And returns u&o reduced to 41 bits.
func (u U41) And[Int Integer](o Int) U41 { return U41.cast(u & U41(o)) }

// Or returns u|o reduced to 41 bits.
func (u U41) Or[Int Integer](o Int) U41 { return U41.cast(u | U41(o)) }

// Xor returns u^o reduced to 41 bits.
func (u U41) Xor[Int Integer](o Int) U41 { return U41.cast(u ^ U41(o)) }

// Shr returns u>>o reduced to 41 bits.
func (u U41) Shr[Int Integer](o Int) U41 { return U41.cast(u >> o) }

// Shl returns u<<o reduced to 41 bits.
func (u U41) Shl[Int Integer](o Int) U41 { return U41.cast(u << o) }

// Not returns bitwise complement of u reduced to 41 bits.
func (u U41) Not() U41 { return U41.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U41) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U41) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U41 value.
func (u U41) Signed() I41 { return I41.cast(I41(u)) }

// Clamp returns value saturated into the representable range of U41.
func (u U41) Clamp[Int Integer](value Int) U41 {
	return U41(min(uint64(max(value, 0)), 0x1ffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U41) Clip(bits int) U41 {
	m := U41(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U41) Bit(index int) U41 {
	if index < 0 {
		index = 41 + index
	}
	return (u >> U41(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U41) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 41 + index
	}
	bit := U41(1) << U41(index)
	*u = U41.cast((*u &^ bit) | ((U41(v) & 1) << U41(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U41) Bits(lo, hi int) U41 {
	p := 41
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U41((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U41(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U41) SetBits[Int Integer](lo, hi int, v Int) {
	p := 41
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U41((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U41.cast((*u &^ mask) | ((U41(v) << U41(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U41) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 41 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U41) At(lo int, hi ...int) Range[U41] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 41 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 41 + last
		}
	}
	return Range[U41]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 23}
}

// Byte returns the byte at index idx.
func (u U41) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U41) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 41 + lo
	}
	mask := U41(uint64(0xff) << lo)
	*u = U41.cast((*u &^ mask) | ((U41(v) << uint(lo)) & mask))
}

// I41 is an 41-bit signed integer in two's complement.
type I41 int64

// AsI41 returns a I41 representing v reduced to 41 bits.
func AsI41[Int Integer](v Int) I41 { return I41.cast(I41(v)) }

func (I41) nbits() int           { return 41 }
func (I41) width() (w [41]uint8) { return }
func (i I41) cast() I41          { return i << 23 >> 23 }

// Set assigns v reduced to 41 bits to u.
func (i *I41) Set[Int Integer](v Int) I41 { *i = I41(v).cast(); return *i }

// Add returns i+o reduced to 41 bits.
func (i I41) Add[Int Integer](o Int) I41 { return I41.cast(i + I41(o)) }

// Sub returns i-o reduced to 41 bits.
func (i I41) Sub[Int Integer](o Int) I41 { return I41.cast(i - I41(o)) }

// Inc returns i+1 reduced to 41 bits.
func (i I41) Inc() I41 { return I41.cast(i + 1) }

// Dec returns i-1 reduced to 41 bits.
func (i I41) Dec() I41 { return I41.cast(i - 1) }

// Mul returns i*o reduced to 41 bits.
func (i I41) Mul[Int Integer](o Int) I41 { return I41.cast(i * I41(o)) }

// Div returns i divided by o.
func (i I41) Div(o I41) I41 { return I41.cast(i / o) }

// Mod returns i modulo o.
func (i I41) Mod(o I41) I41 { return I41.cast(i % o) }

// And returns i&o reduced to 41 bits.
func (i I41) And[Int Integer](o Int) I41 { return I41.cast(i & I41(o)) }

// Or returns i|o reduced to 41 bits.
func (i I41) Or[Int Integer](o Int) I41 { return I41.cast(i | I41(o)) }

// Xor returns i^o reduced to 41 bits.
func (i I41) Xor[Int Integer](o Int) I41 { return I41.cast(i ^ I41(o)) }

// Shr returns i>>o reduced to 41 bits.
func (i I41) Shr[Int Integer](o Int) I41 { return I41.cast(i >> o) }

// Shl returns i<<o reduced to 41 bits.
func (i I41) Shl[Int Integer](o Int) I41 { return I41.cast(i << o) }

// Not returns bitwise complement of i reduced to 41 bits.
func (i I41) Not() I41 { return I41.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I41) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I41) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U41 bit pattern.
func (i I41) Unsigned() U41 { return U41.cast(U41(i)) }

// Clamp returns value saturated into the representable range of I41.
func (i I41) Clamp[Int Integer](value Int) I41 {
	if value < 0 {
		return I41(max(int64(value), -1099511627776))
	}
	return I41(min(uint64(value), 0xffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 41 bits.
func (i I41) Clip(bits int) I41 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I41(uint64(i)&m^b) - I41(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I41) Bit(index int) I41 {
	if index < 0 {
		index = 41 + index
	}
	return (i >> I41(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I41) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 41 + index
	}
	bit := I41(1) << I41(index)
	*i = I41.cast((*i &^ bit) | ((I41(v) & 1) << I41(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I41) Bits(lo, hi int) I41 {
	p := 41
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I41((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I41(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I41) SetBits[Int Integer](lo, hi int, v Int) {
	p := 41
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I41((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I41.cast((*i &^ mask) | ((I41(v) << I41(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I41) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 41 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I41) At(lo int, hi ...int) Range[I41] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 41 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 41 + last
		}
	}
	return Range[I41]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 23}
}

// Byte returns the byte at index idx.
func (i I41) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I41) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 41 + lo
	}
	mask := I41(uint64(0xff) << lo)
	*i = I41.cast((*i &^ mask) | ((I41(v) << uint(lo)) & mask))
}

// U42 is an 42-bit unsigned integer.
type U42 uint64

// AsU42 returns a U42 representing v reduced to 42 bits.
func AsU42[Int Integer](v Int) U42 { return U42.cast(U42(v)) }

func (U42) nbits() int           { return 42 }
func (U42) width() (w [42]uint8) { return }
func (u U42) mask() U42          { return 0x3ffffffffff }
func (u U42) cast() U42          { return u & u.mask() }

// Set assigns v reduced to 42 bits to u.
func (u *U42) Set[Int Integer](v Int) U42 { *u = U42(v).cast(); return *u }

// Add returns u+o reduced to 42 bits.
func (u U42) Add[Int Integer](o Int) U42 { return U42.cast(u + U42(o)) }

// Sub returns u-o reduced to 42 bits.
func (u U42) Sub[Int Integer](o Int) U42 { return U42.cast(u - U42(o)) }

// Inc returns u+1 reduced to 42 bits.
func (u U42) Inc() U42 { return U42.cast(u + 1) }

// Dec returns u-1 reduced to 42 bits.
func (u U42) Dec() U42 { return U42.cast(u - 1) }

// Mul returns u*o reduced to 42 bits.
func (u U42) Mul[Int Integer](o Int) U42 { return U42.cast(u * U42(o)) }

// Div returns u divided by o.
func (u U42) Div(o U42) U42 { return U42.cast(u / o) }

// Mod returns u modulo o.
func (u U42) Mod(o U42) U42 { return U42.cast(u % o) }

// And returns u&o reduced to 42 bits.
func (u U42) And[Int Integer](o Int) U42 { return U42.cast(u & U42(o)) }

// Or returns u|o reduced to 42 bits.
func (u U42) Or[Int Integer](o Int) U42 { return U42.cast(u | U42(o)) }

// Xor returns u^o reduced to 42 bits.
func (u U42) Xor[Int Integer](o Int) U42 { return U42.cast(u ^ U42(o)) }

// Shr returns u>>o reduced to 42 bits.
func (u U42) Shr[Int Integer](o Int) U42 { return U42.cast(u >> o) }

// Shl returns u<<o reduced to 42 bits.
func (u U42) Shl[Int Integer](o Int) U42 { return U42.cast(u << o) }

// Not returns bitwise complement of u reduced to 42 bits.
func (u U42) Not() U42 { return U42.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U42) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U42) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U42 value.
func (u U42) Signed() I42 { return I42.cast(I42(u)) }

// Clamp returns value saturated into the representable range of U42.
func (u U42) Clamp[Int Integer](value Int) U42 {
	return U42(min(uint64(max(value, 0)), 0x3ffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U42) Clip(bits int) U42 {
	m := U42(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U42) Bit(index int) U42 {
	if index < 0 {
		index = 42 + index
	}
	return (u >> U42(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U42) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 42 + index
	}
	bit := U42(1) << U42(index)
	*u = U42.cast((*u &^ bit) | ((U42(v) & 1) << U42(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U42) Bits(lo, hi int) U42 {
	p := 42
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U42((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U42(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U42) SetBits[Int Integer](lo, hi int, v Int) {
	p := 42
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U42((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U42.cast((*u &^ mask) | ((U42(v) << U42(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U42) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 42 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U42) At(lo int, hi ...int) Range[U42] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 42 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 42 + last
		}
	}
	return Range[U42]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 22}
}

// Byte returns the byte at index idx.
func (u U42) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U42) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 42 + lo
	}
	mask := U42(uint64(0xff) << lo)
	*u = U42.cast((*u &^ mask) | ((U42(v) << uint(lo)) & mask))
}

// I42 is an 42-bit signed integer in two's complement.
type I42 int64

// AsI42 returns a I42 representing v reduced to 42 bits.
func AsI42[Int Integer](v Int) I42 { return I42.cast(I42(v)) }

func (I42) nbits() int           { return 42 }
func (I42) width() (w [42]uint8) { return }
func (i I42) cast() I42          { return i << 22 >> 22 }

// Set assigns v reduced to 42 bits to u.
func (i *I42) Set[Int Integer](v Int) I42 { *i = I42(v).cast(); return *i }

// Add returns i+o reduced to 42 bits.
func (i I42) Add[Int Integer](o Int) I42 { return I42.cast(i + I42(o)) }

// Sub returns i-o reduced to 42 bits.
func (i I42) Sub[Int Integer](o Int) I42 { return I42.cast(i - I42(o)) }

// Inc returns i+1 reduced to 42 bits.
func (i I42) Inc() I42 { return I42.cast(i + 1) }

// Dec returns i-1 reduced to 42 bits.
func (i I42) Dec() I42 { return I42.cast(i - 1) }

// Mul returns i*o reduced to 42 bits.
func (i I42) Mul[Int Integer](o Int) I42 { return I42.cast(i * I42(o)) }

// Div returns i divided by o.
func (i I42) Div(o I42) I42 { return I42.cast(i / o) }

// Mod returns i modulo o.
func (i I42) Mod(o I42) I42 { return I42.cast(i % o) }

// And returns i&o reduced to 42 bits.
func (i I42) And[Int Integer](o Int) I42 { return I42.cast(i & I42(o)) }

// Or returns i|o reduced to 42 bits.
func (i I42) Or[Int Integer](o Int) I42 { return I42.cast(i | I42(o)) }

// Xor returns i^o reduced to 42 bits.
func (i I42) Xor[Int Integer](o Int) I42 { return I42.cast(i ^ I42(o)) }

// Shr returns i>>o reduced to 42 bits.
func (i I42) Shr[Int Integer](o Int) I42 { return I42.cast(i >> o) }

// Shl returns i<<o reduced to 42 bits.
func (i I42) Shl[Int Integer](o Int) I42 { return I42.cast(i << o) }

// Not returns bitwise complement of i reduced to 42 bits.
func (i I42) Not() I42 { return I42.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I42) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I42) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U42 bit pattern.
func (i I42) Unsigned() U42 { return U42.cast(U42(i)) }

// Clamp returns value saturated into the representable range of I42.
func (i I42) Clamp[Int Integer](value Int) I42 {
	if value < 0 {
		return I42(max(int64(value), -2199023255552))
	}
	return I42(min(uint64(value), 0x1ffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 42 bits.
func (i I42) Clip(bits int) I42 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I42(uint64(i)&m^b) - I42(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I42) Bit(index int) I42 {
	if index < 0 {
		index = 42 + index
	}
	return (i >> I42(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I42) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 42 + index
	}
	bit := I42(1) << I42(index)
	*i = I42.cast((*i &^ bit) | ((I42(v) & 1) << I42(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I42) Bits(lo, hi int) I42 {
	p := 42
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I42((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I42(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I42) SetBits[Int Integer](lo, hi int, v Int) {
	p := 42
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I42((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I42.cast((*i &^ mask) | ((I42(v) << I42(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I42) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 42 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I42) At(lo int, hi ...int) Range[I42] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 42 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 42 + last
		}
	}
	return Range[I42]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 22}
}

// Byte returns the byte at index idx.
func (i I42) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I42) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 42 + lo
	}
	mask := I42(uint64(0xff) << lo)
	*i = I42.cast((*i &^ mask) | ((I42(v) << uint(lo)) & mask))
}

// U43 is an 43-bit unsigned integer.
type U43 uint64

// AsU43 returns a U43 representing v reduced to 43 bits.
func AsU43[Int Integer](v Int) U43 { return U43.cast(U43(v)) }

func (U43) nbits() int           { return 43 }
func (U43) width() (w [43]uint8) { return }
func (u U43) mask() U43          { return 0x7ffffffffff }
func (u U43) cast() U43          { return u & u.mask() }

// Set assigns v reduced to 43 bits to u.
func (u *U43) Set[Int Integer](v Int) U43 { *u = U43(v).cast(); return *u }

// Add returns u+o reduced to 43 bits.
func (u U43) Add[Int Integer](o Int) U43 { return U43.cast(u + U43(o)) }

// Sub returns u-o reduced to 43 bits.
func (u U43) Sub[Int Integer](o Int) U43 { return U43.cast(u - U43(o)) }

// Inc returns u+1 reduced to 43 bits.
func (u U43) Inc() U43 { return U43.cast(u + 1) }

// Dec returns u-1 reduced to 43 bits.
func (u U43) Dec() U43 { return U43.cast(u - 1) }

// Mul returns u*o reduced to 43 bits.
func (u U43) Mul[Int Integer](o Int) U43 { return U43.cast(u * U43(o)) }

// Div returns u divided by o.
func (u U43) Div(o U43) U43 { return U43.cast(u / o) }

// Mod returns u modulo o.
func (u U43) Mod(o U43) U43 { return U43.cast(u % o) }

// And returns u&o reduced to 43 bits.
func (u U43) And[Int Integer](o Int) U43 { return U43.cast(u & U43(o)) }

// Or returns u|o reduced to 43 bits.
func (u U43) Or[Int Integer](o Int) U43 { return U43.cast(u | U43(o)) }

// Xor returns u^o reduced to 43 bits.
func (u U43) Xor[Int Integer](o Int) U43 { return U43.cast(u ^ U43(o)) }

// Shr returns u>>o reduced to 43 bits.
func (u U43) Shr[Int Integer](o Int) U43 { return U43.cast(u >> o) }

// Shl returns u<<o reduced to 43 bits.
func (u U43) Shl[Int Integer](o Int) U43 { return U43.cast(u << o) }

// Not returns bitwise complement of u reduced to 43 bits.
func (u U43) Not() U43 { return U43.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U43) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U43) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U43 value.
func (u U43) Signed() I43 { return I43.cast(I43(u)) }

// Clamp returns value saturated into the representable range of U43.
func (u U43) Clamp[Int Integer](value Int) U43 {
	return U43(min(uint64(max(value, 0)), 0x7ffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U43) Clip(bits int) U43 {
	m := U43(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U43) Bit(index int) U43 {
	if index < 0 {
		index = 43 + index
	}
	return (u >> U43(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U43) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 43 + index
	}
	bit := U43(1) << U43(index)
	*u = U43.cast((*u &^ bit) | ((U43(v) & 1) << U43(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U43) Bits(lo, hi int) U43 {
	p := 43
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U43((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U43(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U43) SetBits[Int Integer](lo, hi int, v Int) {
	p := 43
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U43((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U43.cast((*u &^ mask) | ((U43(v) << U43(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U43) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 43 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U43) At(lo int, hi ...int) Range[U43] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 43 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 43 + last
		}
	}
	return Range[U43]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 21}
}

// Byte returns the byte at index idx.
func (u U43) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U43) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 43 + lo
	}
	mask := U43(uint64(0xff) << lo)
	*u = U43.cast((*u &^ mask) | ((U43(v) << uint(lo)) & mask))
}

// I43 is an 43-bit signed integer in two's complement.
type I43 int64

// AsI43 returns a I43 representing v reduced to 43 bits.
func AsI43[Int Integer](v Int) I43 { return I43.cast(I43(v)) }

func (I43) nbits() int           { return 43 }
func (I43) width() (w [43]uint8) { return }
func (i I43) cast() I43          { return i << 21 >> 21 }

// Set assigns v reduced to 43 bits to u.
func (i *I43) Set[Int Integer](v Int) I43 { *i = I43(v).cast(); return *i }

// Add returns i+o reduced to 43 bits.
func (i I43) Add[Int Integer](o Int) I43 { return I43.cast(i + I43(o)) }

// Sub returns i-o reduced to 43 bits.
func (i I43) Sub[Int Integer](o Int) I43 { return I43.cast(i - I43(o)) }

// Inc returns i+1 reduced to 43 bits.
func (i I43) Inc() I43 { return I43.cast(i + 1) }

// Dec returns i-1 reduced to 43 bits.
func (i I43) Dec() I43 { return I43.cast(i - 1) }

// Mul returns i*o reduced to 43 bits.
func (i I43) Mul[Int Integer](o Int) I43 { return I43.cast(i * I43(o)) }

// Div returns i divided by o.
func (i I43) Div(o I43) I43 { return I43.cast(i / o) }

// Mod returns i modulo o.
func (i I43) Mod(o I43) I43 { return I43.cast(i % o) }

// And returns i&o reduced to 43 bits.
func (i I43) And[Int Integer](o Int) I43 { return I43.cast(i & I43(o)) }

// Or returns i|o reduced to 43 bits.
func (i I43) Or[Int Integer](o Int) I43 { return I43.cast(i | I43(o)) }

// Xor returns i^o reduced to 43 bits.
func (i I43) Xor[Int Integer](o Int) I43 { return I43.cast(i ^ I43(o)) }

// Shr returns i>>o reduced to 43 bits.
func (i I43) Shr[Int Integer](o Int) I43 { return I43.cast(i >> o) }

// Shl returns i<<o reduced to 43 bits.
func (i I43) Shl[Int Integer](o Int) I43 { return I43.cast(i << o) }

// Not returns bitwise complement of i reduced to 43 bits.
func (i I43) Not() I43 { return I43.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I43) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I43) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U43 bit pattern.
func (i I43) Unsigned() U43 { return U43.cast(U43(i)) }

// Clamp returns value saturated into the representable range of I43.
func (i I43) Clamp[Int Integer](value Int) I43 {
	if value < 0 {
		return I43(max(int64(value), -4398046511104))
	}
	return I43(min(uint64(value), 0x3ffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 43 bits.
func (i I43) Clip(bits int) I43 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I43(uint64(i)&m^b) - I43(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I43) Bit(index int) I43 {
	if index < 0 {
		index = 43 + index
	}
	return (i >> I43(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I43) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 43 + index
	}
	bit := I43(1) << I43(index)
	*i = I43.cast((*i &^ bit) | ((I43(v) & 1) << I43(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I43) Bits(lo, hi int) I43 {
	p := 43
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I43((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I43(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I43) SetBits[Int Integer](lo, hi int, v Int) {
	p := 43
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I43((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I43.cast((*i &^ mask) | ((I43(v) << I43(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I43) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 43 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I43) At(lo int, hi ...int) Range[I43] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 43 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 43 + last
		}
	}
	return Range[I43]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 21}
}

// Byte returns the byte at index idx.
func (i I43) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I43) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 43 + lo
	}
	mask := I43(uint64(0xff) << lo)
	*i = I43.cast((*i &^ mask) | ((I43(v) << uint(lo)) & mask))
}

// U44 is an 44-bit unsigned integer.
type U44 uint64

// AsU44 returns a U44 representing v reduced to 44 bits.
func AsU44[Int Integer](v Int) U44 { return U44.cast(U44(v)) }

func (U44) nbits() int           { return 44 }
func (U44) width() (w [44]uint8) { return }
func (u U44) mask() U44          { return 0xfffffffffff }
func (u U44) cast() U44          { return u & u.mask() }

// Set assigns v reduced to 44 bits to u.
func (u *U44) Set[Int Integer](v Int) U44 { *u = U44(v).cast(); return *u }

// Add returns u+o reduced to 44 bits.
func (u U44) Add[Int Integer](o Int) U44 { return U44.cast(u + U44(o)) }

// Sub returns u-o reduced to 44 bits.
func (u U44) Sub[Int Integer](o Int) U44 { return U44.cast(u - U44(o)) }

// Inc returns u+1 reduced to 44 bits.
func (u U44) Inc() U44 { return U44.cast(u + 1) }

// Dec returns u-1 reduced to 44 bits.
func (u U44) Dec() U44 { return U44.cast(u - 1) }

// Mul returns u*o reduced to 44 bits.
func (u U44) Mul[Int Integer](o Int) U44 { return U44.cast(u * U44(o)) }

// Div returns u divided by o.
func (u U44) Div(o U44) U44 { return U44.cast(u / o) }

// Mod returns u modulo o.
func (u U44) Mod(o U44) U44 { return U44.cast(u % o) }

// And returns u&o reduced to 44 bits.
func (u U44) And[Int Integer](o Int) U44 { return U44.cast(u & U44(o)) }

// Or returns u|o reduced to 44 bits.
func (u U44) Or[Int Integer](o Int) U44 { return U44.cast(u | U44(o)) }

// Xor returns u^o reduced to 44 bits.
func (u U44) Xor[Int Integer](o Int) U44 { return U44.cast(u ^ U44(o)) }

// Shr returns u>>o reduced to 44 bits.
func (u U44) Shr[Int Integer](o Int) U44 { return U44.cast(u >> o) }

// Shl returns u<<o reduced to 44 bits.
func (u U44) Shl[Int Integer](o Int) U44 { return U44.cast(u << o) }

// Not returns bitwise complement of u reduced to 44 bits.
func (u U44) Not() U44 { return U44.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U44) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U44) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U44 value.
func (u U44) Signed() I44 { return I44.cast(I44(u)) }

// Clamp returns value saturated into the representable range of U44.
func (u U44) Clamp[Int Integer](value Int) U44 {
	return U44(min(uint64(max(value, 0)), 0xfffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U44) Clip(bits int) U44 {
	m := U44(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U44) Bit(index int) U44 {
	if index < 0 {
		index = 44 + index
	}
	return (u >> U44(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U44) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 44 + index
	}
	bit := U44(1) << U44(index)
	*u = U44.cast((*u &^ bit) | ((U44(v) & 1) << U44(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U44) Bits(lo, hi int) U44 {
	p := 44
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U44((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U44(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U44) SetBits[Int Integer](lo, hi int, v Int) {
	p := 44
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U44((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U44.cast((*u &^ mask) | ((U44(v) << U44(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U44) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 44 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U44) At(lo int, hi ...int) Range[U44] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 44 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 44 + last
		}
	}
	return Range[U44]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 20}
}

// Byte returns the byte at index idx.
func (u U44) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U44) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 44 + lo
	}
	mask := U44(uint64(0xff) << lo)
	*u = U44.cast((*u &^ mask) | ((U44(v) << uint(lo)) & mask))
}

// I44 is an 44-bit signed integer in two's complement.
type I44 int64

// AsI44 returns a I44 representing v reduced to 44 bits.
func AsI44[Int Integer](v Int) I44 { return I44.cast(I44(v)) }

func (I44) nbits() int           { return 44 }
func (I44) width() (w [44]uint8) { return }
func (i I44) cast() I44          { return i << 20 >> 20 }

// Set assigns v reduced to 44 bits to u.
func (i *I44) Set[Int Integer](v Int) I44 { *i = I44(v).cast(); return *i }

// Add returns i+o reduced to 44 bits.
func (i I44) Add[Int Integer](o Int) I44 { return I44.cast(i + I44(o)) }

// Sub returns i-o reduced to 44 bits.
func (i I44) Sub[Int Integer](o Int) I44 { return I44.cast(i - I44(o)) }

// Inc returns i+1 reduced to 44 bits.
func (i I44) Inc() I44 { return I44.cast(i + 1) }

// Dec returns i-1 reduced to 44 bits.
func (i I44) Dec() I44 { return I44.cast(i - 1) }

// Mul returns i*o reduced to 44 bits.
func (i I44) Mul[Int Integer](o Int) I44 { return I44.cast(i * I44(o)) }

// Div returns i divided by o.
func (i I44) Div(o I44) I44 { return I44.cast(i / o) }

// Mod returns i modulo o.
func (i I44) Mod(o I44) I44 { return I44.cast(i % o) }

// And returns i&o reduced to 44 bits.
func (i I44) And[Int Integer](o Int) I44 { return I44.cast(i & I44(o)) }

// Or returns i|o reduced to 44 bits.
func (i I44) Or[Int Integer](o Int) I44 { return I44.cast(i | I44(o)) }

// Xor returns i^o reduced to 44 bits.
func (i I44) Xor[Int Integer](o Int) I44 { return I44.cast(i ^ I44(o)) }

// Shr returns i>>o reduced to 44 bits.
func (i I44) Shr[Int Integer](o Int) I44 { return I44.cast(i >> o) }

// Shl returns i<<o reduced to 44 bits.
func (i I44) Shl[Int Integer](o Int) I44 { return I44.cast(i << o) }

// Not returns bitwise complement of i reduced to 44 bits.
func (i I44) Not() I44 { return I44.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I44) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I44) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U44 bit pattern.
func (i I44) Unsigned() U44 { return U44.cast(U44(i)) }

// Clamp returns value saturated into the representable range of I44.
func (i I44) Clamp[Int Integer](value Int) I44 {
	if value < 0 {
		return I44(max(int64(value), -8796093022208))
	}
	return I44(min(uint64(value), 0x7ffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 44 bits.
func (i I44) Clip(bits int) I44 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I44(uint64(i)&m^b) - I44(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I44) Bit(index int) I44 {
	if index < 0 {
		index = 44 + index
	}
	return (i >> I44(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I44) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 44 + index
	}
	bit := I44(1) << I44(index)
	*i = I44.cast((*i &^ bit) | ((I44(v) & 1) << I44(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I44) Bits(lo, hi int) I44 {
	p := 44
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I44((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I44(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I44) SetBits[Int Integer](lo, hi int, v Int) {
	p := 44
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I44((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I44.cast((*i &^ mask) | ((I44(v) << I44(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I44) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 44 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I44) At(lo int, hi ...int) Range[I44] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 44 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 44 + last
		}
	}
	return Range[I44]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 20}
}

// Byte returns the byte at index idx.
func (i I44) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I44) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 44 + lo
	}
	mask := I44(uint64(0xff) << lo)
	*i = I44.cast((*i &^ mask) | ((I44(v) << uint(lo)) & mask))
}

// U45 is an 45-bit unsigned integer.
type U45 uint64

// AsU45 returns a U45 representing v reduced to 45 bits.
func AsU45[Int Integer](v Int) U45 { return U45.cast(U45(v)) }

func (U45) nbits() int           { return 45 }
func (U45) width() (w [45]uint8) { return }
func (u U45) mask() U45          { return 0x1fffffffffff }
func (u U45) cast() U45          { return u & u.mask() }

// Set assigns v reduced to 45 bits to u.
func (u *U45) Set[Int Integer](v Int) U45 { *u = U45(v).cast(); return *u }

// Add returns u+o reduced to 45 bits.
func (u U45) Add[Int Integer](o Int) U45 { return U45.cast(u + U45(o)) }

// Sub returns u-o reduced to 45 bits.
func (u U45) Sub[Int Integer](o Int) U45 { return U45.cast(u - U45(o)) }

// Inc returns u+1 reduced to 45 bits.
func (u U45) Inc() U45 { return U45.cast(u + 1) }

// Dec returns u-1 reduced to 45 bits.
func (u U45) Dec() U45 { return U45.cast(u - 1) }

// Mul returns u*o reduced to 45 bits.
func (u U45) Mul[Int Integer](o Int) U45 { return U45.cast(u * U45(o)) }

// Div returns u divided by o.
func (u U45) Div(o U45) U45 { return U45.cast(u / o) }

// Mod returns u modulo o.
func (u U45) Mod(o U45) U45 { return U45.cast(u % o) }

// And returns u&o reduced to 45 bits.
func (u U45) And[Int Integer](o Int) U45 { return U45.cast(u & U45(o)) }

// Or returns u|o reduced to 45 bits.
func (u U45) Or[Int Integer](o Int) U45 { return U45.cast(u | U45(o)) }

// Xor returns u^o reduced to 45 bits.
func (u U45) Xor[Int Integer](o Int) U45 { return U45.cast(u ^ U45(o)) }

// Shr returns u>>o reduced to 45 bits.
func (u U45) Shr[Int Integer](o Int) U45 { return U45.cast(u >> o) }

// Shl returns u<<o reduced to 45 bits.
func (u U45) Shl[Int Integer](o Int) U45 { return U45.cast(u << o) }

// Not returns bitwise complement of u reduced to 45 bits.
func (u U45) Not() U45 { return U45.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U45) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U45) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U45 value.
func (u U45) Signed() I45 { return I45.cast(I45(u)) }

// Clamp returns value saturated into the representable range of U45.
func (u U45) Clamp[Int Integer](value Int) U45 {
	return U45(min(uint64(max(value, 0)), 0x1fffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U45) Clip(bits int) U45 {
	m := U45(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U45) Bit(index int) U45 {
	if index < 0 {
		index = 45 + index
	}
	return (u >> U45(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U45) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 45 + index
	}
	bit := U45(1) << U45(index)
	*u = U45.cast((*u &^ bit) | ((U45(v) & 1) << U45(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U45) Bits(lo, hi int) U45 {
	p := 45
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U45((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U45(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U45) SetBits[Int Integer](lo, hi int, v Int) {
	p := 45
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U45((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U45.cast((*u &^ mask) | ((U45(v) << U45(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U45) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 45 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U45) At(lo int, hi ...int) Range[U45] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 45 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 45 + last
		}
	}
	return Range[U45]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 19}
}

// Byte returns the byte at index idx.
func (u U45) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U45) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 45 + lo
	}
	mask := U45(uint64(0xff) << lo)
	*u = U45.cast((*u &^ mask) | ((U45(v) << uint(lo)) & mask))
}

// I45 is an 45-bit signed integer in two's complement.
type I45 int64

// AsI45 returns a I45 representing v reduced to 45 bits.
func AsI45[Int Integer](v Int) I45 { return I45.cast(I45(v)) }

func (I45) nbits() int           { return 45 }
func (I45) width() (w [45]uint8) { return }
func (i I45) cast() I45          { return i << 19 >> 19 }

// Set assigns v reduced to 45 bits to u.
func (i *I45) Set[Int Integer](v Int) I45 { *i = I45(v).cast(); return *i }

// Add returns i+o reduced to 45 bits.
func (i I45) Add[Int Integer](o Int) I45 { return I45.cast(i + I45(o)) }

// Sub returns i-o reduced to 45 bits.
func (i I45) Sub[Int Integer](o Int) I45 { return I45.cast(i - I45(o)) }

// Inc returns i+1 reduced to 45 bits.
func (i I45) Inc() I45 { return I45.cast(i + 1) }

// Dec returns i-1 reduced to 45 bits.
func (i I45) Dec() I45 { return I45.cast(i - 1) }

// Mul returns i*o reduced to 45 bits.
func (i I45) Mul[Int Integer](o Int) I45 { return I45.cast(i * I45(o)) }

// Div returns i divided by o.
func (i I45) Div(o I45) I45 { return I45.cast(i / o) }

// Mod returns i modulo o.
func (i I45) Mod(o I45) I45 { return I45.cast(i % o) }

// And returns i&o reduced to 45 bits.
func (i I45) And[Int Integer](o Int) I45 { return I45.cast(i & I45(o)) }

// Or returns i|o reduced to 45 bits.
func (i I45) Or[Int Integer](o Int) I45 { return I45.cast(i | I45(o)) }

// Xor returns i^o reduced to 45 bits.
func (i I45) Xor[Int Integer](o Int) I45 { return I45.cast(i ^ I45(o)) }

// Shr returns i>>o reduced to 45 bits.
func (i I45) Shr[Int Integer](o Int) I45 { return I45.cast(i >> o) }

// Shl returns i<<o reduced to 45 bits.
func (i I45) Shl[Int Integer](o Int) I45 { return I45.cast(i << o) }

// Not returns bitwise complement of i reduced to 45 bits.
func (i I45) Not() I45 { return I45.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I45) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I45) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U45 bit pattern.
func (i I45) Unsigned() U45 { return U45.cast(U45(i)) }

// Clamp returns value saturated into the representable range of I45.
func (i I45) Clamp[Int Integer](value Int) I45 {
	if value < 0 {
		return I45(max(int64(value), -17592186044416))
	}
	return I45(min(uint64(value), 0xfffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 45 bits.
func (i I45) Clip(bits int) I45 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I45(uint64(i)&m^b) - I45(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I45) Bit(index int) I45 {
	if index < 0 {
		index = 45 + index
	}
	return (i >> I45(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I45) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 45 + index
	}
	bit := I45(1) << I45(index)
	*i = I45.cast((*i &^ bit) | ((I45(v) & 1) << I45(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I45) Bits(lo, hi int) I45 {
	p := 45
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I45((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I45(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I45) SetBits[Int Integer](lo, hi int, v Int) {
	p := 45
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I45((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I45.cast((*i &^ mask) | ((I45(v) << I45(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I45) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 45 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I45) At(lo int, hi ...int) Range[I45] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 45 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 45 + last
		}
	}
	return Range[I45]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 19}
}

// Byte returns the byte at index idx.
func (i I45) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I45) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 45 + lo
	}
	mask := I45(uint64(0xff) << lo)
	*i = I45.cast((*i &^ mask) | ((I45(v) << uint(lo)) & mask))
}

// U46 is an 46-bit unsigned integer.
type U46 uint64

// AsU46 returns a U46 representing v reduced to 46 bits.
func AsU46[Int Integer](v Int) U46 { return U46.cast(U46(v)) }

func (U46) nbits() int           { return 46 }
func (U46) width() (w [46]uint8) { return }
func (u U46) mask() U46          { return 0x3fffffffffff }
func (u U46) cast() U46          { return u & u.mask() }

// Set assigns v reduced to 46 bits to u.
func (u *U46) Set[Int Integer](v Int) U46 { *u = U46(v).cast(); return *u }

// Add returns u+o reduced to 46 bits.
func (u U46) Add[Int Integer](o Int) U46 { return U46.cast(u + U46(o)) }

// Sub returns u-o reduced to 46 bits.
func (u U46) Sub[Int Integer](o Int) U46 { return U46.cast(u - U46(o)) }

// Inc returns u+1 reduced to 46 bits.
func (u U46) Inc() U46 { return U46.cast(u + 1) }

// Dec returns u-1 reduced to 46 bits.
func (u U46) Dec() U46 { return U46.cast(u - 1) }

// Mul returns u*o reduced to 46 bits.
func (u U46) Mul[Int Integer](o Int) U46 { return U46.cast(u * U46(o)) }

// Div returns u divided by o.
func (u U46) Div(o U46) U46 { return U46.cast(u / o) }

// Mod returns u modulo o.
func (u U46) Mod(o U46) U46 { return U46.cast(u % o) }

// And returns u&o reduced to 46 bits.
func (u U46) And[Int Integer](o Int) U46 { return U46.cast(u & U46(o)) }

// Or returns u|o reduced to 46 bits.
func (u U46) Or[Int Integer](o Int) U46 { return U46.cast(u | U46(o)) }

// Xor returns u^o reduced to 46 bits.
func (u U46) Xor[Int Integer](o Int) U46 { return U46.cast(u ^ U46(o)) }

// Shr returns u>>o reduced to 46 bits.
func (u U46) Shr[Int Integer](o Int) U46 { return U46.cast(u >> o) }

// Shl returns u<<o reduced to 46 bits.
func (u U46) Shl[Int Integer](o Int) U46 { return U46.cast(u << o) }

// Not returns bitwise complement of u reduced to 46 bits.
func (u U46) Not() U46 { return U46.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U46) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U46) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U46 value.
func (u U46) Signed() I46 { return I46.cast(I46(u)) }

// Clamp returns value saturated into the representable range of U46.
func (u U46) Clamp[Int Integer](value Int) U46 {
	return U46(min(uint64(max(value, 0)), 0x3fffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U46) Clip(bits int) U46 {
	m := U46(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U46) Bit(index int) U46 {
	if index < 0 {
		index = 46 + index
	}
	return (u >> U46(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U46) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 46 + index
	}
	bit := U46(1) << U46(index)
	*u = U46.cast((*u &^ bit) | ((U46(v) & 1) << U46(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U46) Bits(lo, hi int) U46 {
	p := 46
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U46((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U46(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U46) SetBits[Int Integer](lo, hi int, v Int) {
	p := 46
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U46((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U46.cast((*u &^ mask) | ((U46(v) << U46(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U46) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 46 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U46) At(lo int, hi ...int) Range[U46] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 46 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 46 + last
		}
	}
	return Range[U46]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 18}
}

// Byte returns the byte at index idx.
func (u U46) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U46) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 46 + lo
	}
	mask := U46(uint64(0xff) << lo)
	*u = U46.cast((*u &^ mask) | ((U46(v) << uint(lo)) & mask))
}

// I46 is an 46-bit signed integer in two's complement.
type I46 int64

// AsI46 returns a I46 representing v reduced to 46 bits.
func AsI46[Int Integer](v Int) I46 { return I46.cast(I46(v)) }

func (I46) nbits() int           { return 46 }
func (I46) width() (w [46]uint8) { return }
func (i I46) cast() I46          { return i << 18 >> 18 }

// Set assigns v reduced to 46 bits to u.
func (i *I46) Set[Int Integer](v Int) I46 { *i = I46(v).cast(); return *i }

// Add returns i+o reduced to 46 bits.
func (i I46) Add[Int Integer](o Int) I46 { return I46.cast(i + I46(o)) }

// Sub returns i-o reduced to 46 bits.
func (i I46) Sub[Int Integer](o Int) I46 { return I46.cast(i - I46(o)) }

// Inc returns i+1 reduced to 46 bits.
func (i I46) Inc() I46 { return I46.cast(i + 1) }

// Dec returns i-1 reduced to 46 bits.
func (i I46) Dec() I46 { return I46.cast(i - 1) }

// Mul returns i*o reduced to 46 bits.
func (i I46) Mul[Int Integer](o Int) I46 { return I46.cast(i * I46(o)) }

// Div returns i divided by o.
func (i I46) Div(o I46) I46 { return I46.cast(i / o) }

// Mod returns i modulo o.
func (i I46) Mod(o I46) I46 { return I46.cast(i % o) }

// And returns i&o reduced to 46 bits.
func (i I46) And[Int Integer](o Int) I46 { return I46.cast(i & I46(o)) }

// Or returns i|o reduced to 46 bits.
func (i I46) Or[Int Integer](o Int) I46 { return I46.cast(i | I46(o)) }

// Xor returns i^o reduced to 46 bits.
func (i I46) Xor[Int Integer](o Int) I46 { return I46.cast(i ^ I46(o)) }

// Shr returns i>>o reduced to 46 bits.
func (i I46) Shr[Int Integer](o Int) I46 { return I46.cast(i >> o) }

// Shl returns i<<o reduced to 46 bits.
func (i I46) Shl[Int Integer](o Int) I46 { return I46.cast(i << o) }

// Not returns bitwise complement of i reduced to 46 bits.
func (i I46) Not() I46 { return I46.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I46) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I46) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U46 bit pattern.
func (i I46) Unsigned() U46 { return U46.cast(U46(i)) }

// Clamp returns value saturated into the representable range of I46.
func (i I46) Clamp[Int Integer](value Int) I46 {
	if value < 0 {
		return I46(max(int64(value), -35184372088832))
	}
	return I46(min(uint64(value), 0x1fffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 46 bits.
func (i I46) Clip(bits int) I46 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I46(uint64(i)&m^b) - I46(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I46) Bit(index int) I46 {
	if index < 0 {
		index = 46 + index
	}
	return (i >> I46(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I46) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 46 + index
	}
	bit := I46(1) << I46(index)
	*i = I46.cast((*i &^ bit) | ((I46(v) & 1) << I46(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I46) Bits(lo, hi int) I46 {
	p := 46
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I46((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I46(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I46) SetBits[Int Integer](lo, hi int, v Int) {
	p := 46
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I46((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I46.cast((*i &^ mask) | ((I46(v) << I46(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I46) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 46 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I46) At(lo int, hi ...int) Range[I46] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 46 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 46 + last
		}
	}
	return Range[I46]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 18}
}

// Byte returns the byte at index idx.
func (i I46) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I46) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 46 + lo
	}
	mask := I46(uint64(0xff) << lo)
	*i = I46.cast((*i &^ mask) | ((I46(v) << uint(lo)) & mask))
}

// U47 is an 47-bit unsigned integer.
type U47 uint64

// AsU47 returns a U47 representing v reduced to 47 bits.
func AsU47[Int Integer](v Int) U47 { return U47.cast(U47(v)) }

func (U47) nbits() int           { return 47 }
func (U47) width() (w [47]uint8) { return }
func (u U47) mask() U47          { return 0x7fffffffffff }
func (u U47) cast() U47          { return u & u.mask() }

// Set assigns v reduced to 47 bits to u.
func (u *U47) Set[Int Integer](v Int) U47 { *u = U47(v).cast(); return *u }

// Add returns u+o reduced to 47 bits.
func (u U47) Add[Int Integer](o Int) U47 { return U47.cast(u + U47(o)) }

// Sub returns u-o reduced to 47 bits.
func (u U47) Sub[Int Integer](o Int) U47 { return U47.cast(u - U47(o)) }

// Inc returns u+1 reduced to 47 bits.
func (u U47) Inc() U47 { return U47.cast(u + 1) }

// Dec returns u-1 reduced to 47 bits.
func (u U47) Dec() U47 { return U47.cast(u - 1) }

// Mul returns u*o reduced to 47 bits.
func (u U47) Mul[Int Integer](o Int) U47 { return U47.cast(u * U47(o)) }

// Div returns u divided by o.
func (u U47) Div(o U47) U47 { return U47.cast(u / o) }

// Mod returns u modulo o.
func (u U47) Mod(o U47) U47 { return U47.cast(u % o) }

// And returns u&o reduced to 47 bits.
func (u U47) And[Int Integer](o Int) U47 { return U47.cast(u & U47(o)) }

// Or returns u|o reduced to 47 bits.
func (u U47) Or[Int Integer](o Int) U47 { return U47.cast(u | U47(o)) }

// Xor returns u^o reduced to 47 bits.
func (u U47) Xor[Int Integer](o Int) U47 { return U47.cast(u ^ U47(o)) }

// Shr returns u>>o reduced to 47 bits.
func (u U47) Shr[Int Integer](o Int) U47 { return U47.cast(u >> o) }

// Shl returns u<<o reduced to 47 bits.
func (u U47) Shl[Int Integer](o Int) U47 { return U47.cast(u << o) }

// Not returns bitwise complement of u reduced to 47 bits.
func (u U47) Not() U47 { return U47.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U47) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U47) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U47 value.
func (u U47) Signed() I47 { return I47.cast(I47(u)) }

// Clamp returns value saturated into the representable range of U47.
func (u U47) Clamp[Int Integer](value Int) U47 {
	return U47(min(uint64(max(value, 0)), 0x7fffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U47) Clip(bits int) U47 {
	m := U47(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U47) Bit(index int) U47 {
	if index < 0 {
		index = 47 + index
	}
	return (u >> U47(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U47) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 47 + index
	}
	bit := U47(1) << U47(index)
	*u = U47.cast((*u &^ bit) | ((U47(v) & 1) << U47(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U47) Bits(lo, hi int) U47 {
	p := 47
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U47((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U47(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U47) SetBits[Int Integer](lo, hi int, v Int) {
	p := 47
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U47((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U47.cast((*u &^ mask) | ((U47(v) << U47(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U47) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 47 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U47) At(lo int, hi ...int) Range[U47] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 47 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 47 + last
		}
	}
	return Range[U47]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 17}
}

// Byte returns the byte at index idx.
func (u U47) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U47) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 47 + lo
	}
	mask := U47(uint64(0xff) << lo)
	*u = U47.cast((*u &^ mask) | ((U47(v) << uint(lo)) & mask))
}

// I47 is an 47-bit signed integer in two's complement.
type I47 int64

// AsI47 returns a I47 representing v reduced to 47 bits.
func AsI47[Int Integer](v Int) I47 { return I47.cast(I47(v)) }

func (I47) nbits() int           { return 47 }
func (I47) width() (w [47]uint8) { return }
func (i I47) cast() I47          { return i << 17 >> 17 }

// Set assigns v reduced to 47 bits to u.
func (i *I47) Set[Int Integer](v Int) I47 { *i = I47(v).cast(); return *i }

// Add returns i+o reduced to 47 bits.
func (i I47) Add[Int Integer](o Int) I47 { return I47.cast(i + I47(o)) }

// Sub returns i-o reduced to 47 bits.
func (i I47) Sub[Int Integer](o Int) I47 { return I47.cast(i - I47(o)) }

// Inc returns i+1 reduced to 47 bits.
func (i I47) Inc() I47 { return I47.cast(i + 1) }

// Dec returns i-1 reduced to 47 bits.
func (i I47) Dec() I47 { return I47.cast(i - 1) }

// Mul returns i*o reduced to 47 bits.
func (i I47) Mul[Int Integer](o Int) I47 { return I47.cast(i * I47(o)) }

// Div returns i divided by o.
func (i I47) Div(o I47) I47 { return I47.cast(i / o) }

// Mod returns i modulo o.
func (i I47) Mod(o I47) I47 { return I47.cast(i % o) }

// And returns i&o reduced to 47 bits.
func (i I47) And[Int Integer](o Int) I47 { return I47.cast(i & I47(o)) }

// Or returns i|o reduced to 47 bits.
func (i I47) Or[Int Integer](o Int) I47 { return I47.cast(i | I47(o)) }

// Xor returns i^o reduced to 47 bits.
func (i I47) Xor[Int Integer](o Int) I47 { return I47.cast(i ^ I47(o)) }

// Shr returns i>>o reduced to 47 bits.
func (i I47) Shr[Int Integer](o Int) I47 { return I47.cast(i >> o) }

// Shl returns i<<o reduced to 47 bits.
func (i I47) Shl[Int Integer](o Int) I47 { return I47.cast(i << o) }

// Not returns bitwise complement of i reduced to 47 bits.
func (i I47) Not() I47 { return I47.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I47) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I47) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U47 bit pattern.
func (i I47) Unsigned() U47 { return U47.cast(U47(i)) }

// Clamp returns value saturated into the representable range of I47.
func (i I47) Clamp[Int Integer](value Int) I47 {
	if value < 0 {
		return I47(max(int64(value), -70368744177664))
	}
	return I47(min(uint64(value), 0x3fffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 47 bits.
func (i I47) Clip(bits int) I47 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I47(uint64(i)&m^b) - I47(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I47) Bit(index int) I47 {
	if index < 0 {
		index = 47 + index
	}
	return (i >> I47(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I47) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 47 + index
	}
	bit := I47(1) << I47(index)
	*i = I47.cast((*i &^ bit) | ((I47(v) & 1) << I47(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I47) Bits(lo, hi int) I47 {
	p := 47
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I47((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I47(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I47) SetBits[Int Integer](lo, hi int, v Int) {
	p := 47
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I47((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I47.cast((*i &^ mask) | ((I47(v) << I47(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I47) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 47 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I47) At(lo int, hi ...int) Range[I47] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 47 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 47 + last
		}
	}
	return Range[I47]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 17}
}

// Byte returns the byte at index idx.
func (i I47) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I47) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 47 + lo
	}
	mask := I47(uint64(0xff) << lo)
	*i = I47.cast((*i &^ mask) | ((I47(v) << uint(lo)) & mask))
}

// U48 is an 48-bit unsigned integer.
type U48 uint64

// AsU48 returns a U48 representing v reduced to 48 bits.
func AsU48[Int Integer](v Int) U48 { return U48.cast(U48(v)) }

func (U48) nbits() int           { return 48 }
func (U48) width() (w [48]uint8) { return }
func (u U48) mask() U48          { return 0xffffffffffff }
func (u U48) cast() U48          { return u & u.mask() }

// Set assigns v reduced to 48 bits to u.
func (u *U48) Set[Int Integer](v Int) U48 { *u = U48(v).cast(); return *u }

// Add returns u+o reduced to 48 bits.
func (u U48) Add[Int Integer](o Int) U48 { return U48.cast(u + U48(o)) }

// Sub returns u-o reduced to 48 bits.
func (u U48) Sub[Int Integer](o Int) U48 { return U48.cast(u - U48(o)) }

// Inc returns u+1 reduced to 48 bits.
func (u U48) Inc() U48 { return U48.cast(u + 1) }

// Dec returns u-1 reduced to 48 bits.
func (u U48) Dec() U48 { return U48.cast(u - 1) }

// Mul returns u*o reduced to 48 bits.
func (u U48) Mul[Int Integer](o Int) U48 { return U48.cast(u * U48(o)) }

// Div returns u divided by o.
func (u U48) Div(o U48) U48 { return U48.cast(u / o) }

// Mod returns u modulo o.
func (u U48) Mod(o U48) U48 { return U48.cast(u % o) }

// And returns u&o reduced to 48 bits.
func (u U48) And[Int Integer](o Int) U48 { return U48.cast(u & U48(o)) }

// Or returns u|o reduced to 48 bits.
func (u U48) Or[Int Integer](o Int) U48 { return U48.cast(u | U48(o)) }

// Xor returns u^o reduced to 48 bits.
func (u U48) Xor[Int Integer](o Int) U48 { return U48.cast(u ^ U48(o)) }

// Shr returns u>>o reduced to 48 bits.
func (u U48) Shr[Int Integer](o Int) U48 { return U48.cast(u >> o) }

// Shl returns u<<o reduced to 48 bits.
func (u U48) Shl[Int Integer](o Int) U48 { return U48.cast(u << o) }

// Not returns bitwise complement of u reduced to 48 bits.
func (u U48) Not() U48 { return U48.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U48) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U48) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U48 value.
func (u U48) Signed() I48 { return I48.cast(I48(u)) }

// Clamp returns value saturated into the representable range of U48.
func (u U48) Clamp[Int Integer](value Int) U48 {
	return U48(min(uint64(max(value, 0)), 0xffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U48) Clip(bits int) U48 {
	m := U48(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U48) Bit(index int) U48 {
	if index < 0 {
		index = 48 + index
	}
	return (u >> U48(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U48) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 48 + index
	}
	bit := U48(1) << U48(index)
	*u = U48.cast((*u &^ bit) | ((U48(v) & 1) << U48(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U48) Bits(lo, hi int) U48 {
	p := 48
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U48((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U48(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U48) SetBits[Int Integer](lo, hi int, v Int) {
	p := 48
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U48((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U48.cast((*u &^ mask) | ((U48(v) << U48(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U48) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 48 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U48) At(lo int, hi ...int) Range[U48] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 48 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 48 + last
		}
	}
	return Range[U48]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 16}
}

// Byte returns the byte at index idx.
func (u U48) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U48) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 48 + lo
	}
	mask := U48(uint64(0xff) << lo)
	*u = U48.cast((*u &^ mask) | ((U48(v) << uint(lo)) & mask))
}

// I48 is an 48-bit signed integer in two's complement.
type I48 int64

// AsI48 returns a I48 representing v reduced to 48 bits.
func AsI48[Int Integer](v Int) I48 { return I48.cast(I48(v)) }

func (I48) nbits() int           { return 48 }
func (I48) width() (w [48]uint8) { return }
func (i I48) cast() I48          { return i << 16 >> 16 }

// Set assigns v reduced to 48 bits to u.
func (i *I48) Set[Int Integer](v Int) I48 { *i = I48(v).cast(); return *i }

// Add returns i+o reduced to 48 bits.
func (i I48) Add[Int Integer](o Int) I48 { return I48.cast(i + I48(o)) }

// Sub returns i-o reduced to 48 bits.
func (i I48) Sub[Int Integer](o Int) I48 { return I48.cast(i - I48(o)) }

// Inc returns i+1 reduced to 48 bits.
func (i I48) Inc() I48 { return I48.cast(i + 1) }

// Dec returns i-1 reduced to 48 bits.
func (i I48) Dec() I48 { return I48.cast(i - 1) }

// Mul returns i*o reduced to 48 bits.
func (i I48) Mul[Int Integer](o Int) I48 { return I48.cast(i * I48(o)) }

// Div returns i divided by o.
func (i I48) Div(o I48) I48 { return I48.cast(i / o) }

// Mod returns i modulo o.
func (i I48) Mod(o I48) I48 { return I48.cast(i % o) }

// And returns i&o reduced to 48 bits.
func (i I48) And[Int Integer](o Int) I48 { return I48.cast(i & I48(o)) }

// Or returns i|o reduced to 48 bits.
func (i I48) Or[Int Integer](o Int) I48 { return I48.cast(i | I48(o)) }

// Xor returns i^o reduced to 48 bits.
func (i I48) Xor[Int Integer](o Int) I48 { return I48.cast(i ^ I48(o)) }

// Shr returns i>>o reduced to 48 bits.
func (i I48) Shr[Int Integer](o Int) I48 { return I48.cast(i >> o) }

// Shl returns i<<o reduced to 48 bits.
func (i I48) Shl[Int Integer](o Int) I48 { return I48.cast(i << o) }

// Not returns bitwise complement of i reduced to 48 bits.
func (i I48) Not() I48 { return I48.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I48) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I48) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U48 bit pattern.
func (i I48) Unsigned() U48 { return U48.cast(U48(i)) }

// Clamp returns value saturated into the representable range of I48.
func (i I48) Clamp[Int Integer](value Int) I48 {
	if value < 0 {
		return I48(max(int64(value), -140737488355328))
	}
	return I48(min(uint64(value), 0x7fffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 48 bits.
func (i I48) Clip(bits int) I48 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I48(uint64(i)&m^b) - I48(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I48) Bit(index int) I48 {
	if index < 0 {
		index = 48 + index
	}
	return (i >> I48(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I48) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 48 + index
	}
	bit := I48(1) << I48(index)
	*i = I48.cast((*i &^ bit) | ((I48(v) & 1) << I48(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I48) Bits(lo, hi int) I48 {
	p := 48
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I48((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I48(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I48) SetBits[Int Integer](lo, hi int, v Int) {
	p := 48
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I48((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I48.cast((*i &^ mask) | ((I48(v) << I48(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I48) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 48 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I48) At(lo int, hi ...int) Range[I48] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 48 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 48 + last
		}
	}
	return Range[I48]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 16}
}

// Byte returns the byte at index idx.
func (i I48) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I48) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 48 + lo
	}
	mask := I48(uint64(0xff) << lo)
	*i = I48.cast((*i &^ mask) | ((I48(v) << uint(lo)) & mask))
}

// U49 is an 49-bit unsigned integer.
type U49 uint64

// AsU49 returns a U49 representing v reduced to 49 bits.
func AsU49[Int Integer](v Int) U49 { return U49.cast(U49(v)) }

func (U49) nbits() int           { return 49 }
func (U49) width() (w [49]uint8) { return }
func (u U49) mask() U49          { return 0x1ffffffffffff }
func (u U49) cast() U49          { return u & u.mask() }

// Set assigns v reduced to 49 bits to u.
func (u *U49) Set[Int Integer](v Int) U49 { *u = U49(v).cast(); return *u }

// Add returns u+o reduced to 49 bits.
func (u U49) Add[Int Integer](o Int) U49 { return U49.cast(u + U49(o)) }

// Sub returns u-o reduced to 49 bits.
func (u U49) Sub[Int Integer](o Int) U49 { return U49.cast(u - U49(o)) }

// Inc returns u+1 reduced to 49 bits.
func (u U49) Inc() U49 { return U49.cast(u + 1) }

// Dec returns u-1 reduced to 49 bits.
func (u U49) Dec() U49 { return U49.cast(u - 1) }

// Mul returns u*o reduced to 49 bits.
func (u U49) Mul[Int Integer](o Int) U49 { return U49.cast(u * U49(o)) }

// Div returns u divided by o.
func (u U49) Div(o U49) U49 { return U49.cast(u / o) }

// Mod returns u modulo o.
func (u U49) Mod(o U49) U49 { return U49.cast(u % o) }

// And returns u&o reduced to 49 bits.
func (u U49) And[Int Integer](o Int) U49 { return U49.cast(u & U49(o)) }

// Or returns u|o reduced to 49 bits.
func (u U49) Or[Int Integer](o Int) U49 { return U49.cast(u | U49(o)) }

// Xor returns u^o reduced to 49 bits.
func (u U49) Xor[Int Integer](o Int) U49 { return U49.cast(u ^ U49(o)) }

// Shr returns u>>o reduced to 49 bits.
func (u U49) Shr[Int Integer](o Int) U49 { return U49.cast(u >> o) }

// Shl returns u<<o reduced to 49 bits.
func (u U49) Shl[Int Integer](o Int) U49 { return U49.cast(u << o) }

// Not returns bitwise complement of u reduced to 49 bits.
func (u U49) Not() U49 { return U49.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U49) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U49) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U49 value.
func (u U49) Signed() I49 { return I49.cast(I49(u)) }

// Clamp returns value saturated into the representable range of U49.
func (u U49) Clamp[Int Integer](value Int) U49 {
	return U49(min(uint64(max(value, 0)), 0x1ffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U49) Clip(bits int) U49 {
	m := U49(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U49) Bit(index int) U49 {
	if index < 0 {
		index = 49 + index
	}
	return (u >> U49(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U49) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 49 + index
	}
	bit := U49(1) << U49(index)
	*u = U49.cast((*u &^ bit) | ((U49(v) & 1) << U49(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U49) Bits(lo, hi int) U49 {
	p := 49
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U49((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U49(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U49) SetBits[Int Integer](lo, hi int, v Int) {
	p := 49
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U49((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U49.cast((*u &^ mask) | ((U49(v) << U49(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U49) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 49 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U49) At(lo int, hi ...int) Range[U49] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 49 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 49 + last
		}
	}
	return Range[U49]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 15}
}

// Byte returns the byte at index idx.
func (u U49) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U49) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 49 + lo
	}
	mask := U49(uint64(0xff) << lo)
	*u = U49.cast((*u &^ mask) | ((U49(v) << uint(lo)) & mask))
}

// I49 is an 49-bit signed integer in two's complement.
type I49 int64

// AsI49 returns a I49 representing v reduced to 49 bits.
func AsI49[Int Integer](v Int) I49 { return I49.cast(I49(v)) }

func (I49) nbits() int           { return 49 }
func (I49) width() (w [49]uint8) { return }
func (i I49) cast() I49          { return i << 15 >> 15 }

// Set assigns v reduced to 49 bits to u.
func (i *I49) Set[Int Integer](v Int) I49 { *i = I49(v).cast(); return *i }

// Add returns i+o reduced to 49 bits.
func (i I49) Add[Int Integer](o Int) I49 { return I49.cast(i + I49(o)) }

// Sub returns i-o reduced to 49 bits.
func (i I49) Sub[Int Integer](o Int) I49 { return I49.cast(i - I49(o)) }

// Inc returns i+1 reduced to 49 bits.
func (i I49) Inc() I49 { return I49.cast(i + 1) }

// Dec returns i-1 reduced to 49 bits.
func (i I49) Dec() I49 { return I49.cast(i - 1) }

// Mul returns i*o reduced to 49 bits.
func (i I49) Mul[Int Integer](o Int) I49 { return I49.cast(i * I49(o)) }

// Div returns i divided by o.
func (i I49) Div(o I49) I49 { return I49.cast(i / o) }

// Mod returns i modulo o.
func (i I49) Mod(o I49) I49 { return I49.cast(i % o) }

// And returns i&o reduced to 49 bits.
func (i I49) And[Int Integer](o Int) I49 { return I49.cast(i & I49(o)) }

// Or returns i|o reduced to 49 bits.
func (i I49) Or[Int Integer](o Int) I49 { return I49.cast(i | I49(o)) }

// Xor returns i^o reduced to 49 bits.
func (i I49) Xor[Int Integer](o Int) I49 { return I49.cast(i ^ I49(o)) }

// Shr returns i>>o reduced to 49 bits.
func (i I49) Shr[Int Integer](o Int) I49 { return I49.cast(i >> o) }

// Shl returns i<<o reduced to 49 bits.
func (i I49) Shl[Int Integer](o Int) I49 { return I49.cast(i << o) }

// Not returns bitwise complement of i reduced to 49 bits.
func (i I49) Not() I49 { return I49.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I49) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I49) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U49 bit pattern.
func (i I49) Unsigned() U49 { return U49.cast(U49(i)) }

// Clamp returns value saturated into the representable range of I49.
func (i I49) Clamp[Int Integer](value Int) I49 {
	if value < 0 {
		return I49(max(int64(value), -281474976710656))
	}
	return I49(min(uint64(value), 0xffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 49 bits.
func (i I49) Clip(bits int) I49 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I49(uint64(i)&m^b) - I49(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I49) Bit(index int) I49 {
	if index < 0 {
		index = 49 + index
	}
	return (i >> I49(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I49) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 49 + index
	}
	bit := I49(1) << I49(index)
	*i = I49.cast((*i &^ bit) | ((I49(v) & 1) << I49(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I49) Bits(lo, hi int) I49 {
	p := 49
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I49((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I49(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I49) SetBits[Int Integer](lo, hi int, v Int) {
	p := 49
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I49((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I49.cast((*i &^ mask) | ((I49(v) << I49(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I49) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 49 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I49) At(lo int, hi ...int) Range[I49] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 49 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 49 + last
		}
	}
	return Range[I49]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 15}
}

// Byte returns the byte at index idx.
func (i I49) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I49) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 49 + lo
	}
	mask := I49(uint64(0xff) << lo)
	*i = I49.cast((*i &^ mask) | ((I49(v) << uint(lo)) & mask))
}

// U50 is an 50-bit unsigned integer.
type U50 uint64

// AsU50 returns a U50 representing v reduced to 50 bits.
func AsU50[Int Integer](v Int) U50 { return U50.cast(U50(v)) }

func (U50) nbits() int           { return 50 }
func (U50) width() (w [50]uint8) { return }
func (u U50) mask() U50          { return 0x3ffffffffffff }
func (u U50) cast() U50          { return u & u.mask() }

// Set assigns v reduced to 50 bits to u.
func (u *U50) Set[Int Integer](v Int) U50 { *u = U50(v).cast(); return *u }

// Add returns u+o reduced to 50 bits.
func (u U50) Add[Int Integer](o Int) U50 { return U50.cast(u + U50(o)) }

// Sub returns u-o reduced to 50 bits.
func (u U50) Sub[Int Integer](o Int) U50 { return U50.cast(u - U50(o)) }

// Inc returns u+1 reduced to 50 bits.
func (u U50) Inc() U50 { return U50.cast(u + 1) }

// Dec returns u-1 reduced to 50 bits.
func (u U50) Dec() U50 { return U50.cast(u - 1) }

// Mul returns u*o reduced to 50 bits.
func (u U50) Mul[Int Integer](o Int) U50 { return U50.cast(u * U50(o)) }

// Div returns u divided by o.
func (u U50) Div(o U50) U50 { return U50.cast(u / o) }

// Mod returns u modulo o.
func (u U50) Mod(o U50) U50 { return U50.cast(u % o) }

// And returns u&o reduced to 50 bits.
func (u U50) And[Int Integer](o Int) U50 { return U50.cast(u & U50(o)) }

// Or returns u|o reduced to 50 bits.
func (u U50) Or[Int Integer](o Int) U50 { return U50.cast(u | U50(o)) }

// Xor returns u^o reduced to 50 bits.
func (u U50) Xor[Int Integer](o Int) U50 { return U50.cast(u ^ U50(o)) }

// Shr returns u>>o reduced to 50 bits.
func (u U50) Shr[Int Integer](o Int) U50 { return U50.cast(u >> o) }

// Shl returns u<<o reduced to 50 bits.
func (u U50) Shl[Int Integer](o Int) U50 { return U50.cast(u << o) }

// Not returns bitwise complement of u reduced to 50 bits.
func (u U50) Not() U50 { return U50.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U50) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U50) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U50 value.
func (u U50) Signed() I50 { return I50.cast(I50(u)) }

// Clamp returns value saturated into the representable range of U50.
func (u U50) Clamp[Int Integer](value Int) U50 {
	return U50(min(uint64(max(value, 0)), 0x3ffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U50) Clip(bits int) U50 {
	m := U50(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U50) Bit(index int) U50 {
	if index < 0 {
		index = 50 + index
	}
	return (u >> U50(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U50) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 50 + index
	}
	bit := U50(1) << U50(index)
	*u = U50.cast((*u &^ bit) | ((U50(v) & 1) << U50(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U50) Bits(lo, hi int) U50 {
	p := 50
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U50((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U50(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U50) SetBits[Int Integer](lo, hi int, v Int) {
	p := 50
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U50((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U50.cast((*u &^ mask) | ((U50(v) << U50(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U50) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 50 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U50) At(lo int, hi ...int) Range[U50] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 50 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 50 + last
		}
	}
	return Range[U50]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 14}
}

// Byte returns the byte at index idx.
func (u U50) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U50) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 50 + lo
	}
	mask := U50(uint64(0xff) << lo)
	*u = U50.cast((*u &^ mask) | ((U50(v) << uint(lo)) & mask))
}

// I50 is an 50-bit signed integer in two's complement.
type I50 int64

// AsI50 returns a I50 representing v reduced to 50 bits.
func AsI50[Int Integer](v Int) I50 { return I50.cast(I50(v)) }

func (I50) nbits() int           { return 50 }
func (I50) width() (w [50]uint8) { return }
func (i I50) cast() I50          { return i << 14 >> 14 }

// Set assigns v reduced to 50 bits to u.
func (i *I50) Set[Int Integer](v Int) I50 { *i = I50(v).cast(); return *i }

// Add returns i+o reduced to 50 bits.
func (i I50) Add[Int Integer](o Int) I50 { return I50.cast(i + I50(o)) }

// Sub returns i-o reduced to 50 bits.
func (i I50) Sub[Int Integer](o Int) I50 { return I50.cast(i - I50(o)) }

// Inc returns i+1 reduced to 50 bits.
func (i I50) Inc() I50 { return I50.cast(i + 1) }

// Dec returns i-1 reduced to 50 bits.
func (i I50) Dec() I50 { return I50.cast(i - 1) }

// Mul returns i*o reduced to 50 bits.
func (i I50) Mul[Int Integer](o Int) I50 { return I50.cast(i * I50(o)) }

// Div returns i divided by o.
func (i I50) Div(o I50) I50 { return I50.cast(i / o) }

// Mod returns i modulo o.
func (i I50) Mod(o I50) I50 { return I50.cast(i % o) }

// And returns i&o reduced to 50 bits.
func (i I50) And[Int Integer](o Int) I50 { return I50.cast(i & I50(o)) }

// Or returns i|o reduced to 50 bits.
func (i I50) Or[Int Integer](o Int) I50 { return I50.cast(i | I50(o)) }

// Xor returns i^o reduced to 50 bits.
func (i I50) Xor[Int Integer](o Int) I50 { return I50.cast(i ^ I50(o)) }

// Shr returns i>>o reduced to 50 bits.
func (i I50) Shr[Int Integer](o Int) I50 { return I50.cast(i >> o) }

// Shl returns i<<o reduced to 50 bits.
func (i I50) Shl[Int Integer](o Int) I50 { return I50.cast(i << o) }

// Not returns bitwise complement of i reduced to 50 bits.
func (i I50) Not() I50 { return I50.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I50) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I50) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U50 bit pattern.
func (i I50) Unsigned() U50 { return U50.cast(U50(i)) }

// Clamp returns value saturated into the representable range of I50.
func (i I50) Clamp[Int Integer](value Int) I50 {
	if value < 0 {
		return I50(max(int64(value), -562949953421312))
	}
	return I50(min(uint64(value), 0x1ffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 50 bits.
func (i I50) Clip(bits int) I50 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I50(uint64(i)&m^b) - I50(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I50) Bit(index int) I50 {
	if index < 0 {
		index = 50 + index
	}
	return (i >> I50(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I50) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 50 + index
	}
	bit := I50(1) << I50(index)
	*i = I50.cast((*i &^ bit) | ((I50(v) & 1) << I50(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I50) Bits(lo, hi int) I50 {
	p := 50
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I50((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I50(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I50) SetBits[Int Integer](lo, hi int, v Int) {
	p := 50
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I50((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I50.cast((*i &^ mask) | ((I50(v) << I50(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I50) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 50 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I50) At(lo int, hi ...int) Range[I50] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 50 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 50 + last
		}
	}
	return Range[I50]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 14}
}

// Byte returns the byte at index idx.
func (i I50) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I50) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 50 + lo
	}
	mask := I50(uint64(0xff) << lo)
	*i = I50.cast((*i &^ mask) | ((I50(v) << uint(lo)) & mask))
}

// U51 is an 51-bit unsigned integer.
type U51 uint64

// AsU51 returns a U51 representing v reduced to 51 bits.
func AsU51[Int Integer](v Int) U51 { return U51.cast(U51(v)) }

func (U51) nbits() int           { return 51 }
func (U51) width() (w [51]uint8) { return }
func (u U51) mask() U51          { return 0x7ffffffffffff }
func (u U51) cast() U51          { return u & u.mask() }

// Set assigns v reduced to 51 bits to u.
func (u *U51) Set[Int Integer](v Int) U51 { *u = U51(v).cast(); return *u }

// Add returns u+o reduced to 51 bits.
func (u U51) Add[Int Integer](o Int) U51 { return U51.cast(u + U51(o)) }

// Sub returns u-o reduced to 51 bits.
func (u U51) Sub[Int Integer](o Int) U51 { return U51.cast(u - U51(o)) }

// Inc returns u+1 reduced to 51 bits.
func (u U51) Inc() U51 { return U51.cast(u + 1) }

// Dec returns u-1 reduced to 51 bits.
func (u U51) Dec() U51 { return U51.cast(u - 1) }

// Mul returns u*o reduced to 51 bits.
func (u U51) Mul[Int Integer](o Int) U51 { return U51.cast(u * U51(o)) }

// Div returns u divided by o.
func (u U51) Div(o U51) U51 { return U51.cast(u / o) }

// Mod returns u modulo o.
func (u U51) Mod(o U51) U51 { return U51.cast(u % o) }

// And returns u&o reduced to 51 bits.
func (u U51) And[Int Integer](o Int) U51 { return U51.cast(u & U51(o)) }

// Or returns u|o reduced to 51 bits.
func (u U51) Or[Int Integer](o Int) U51 { return U51.cast(u | U51(o)) }

// Xor returns u^o reduced to 51 bits.
func (u U51) Xor[Int Integer](o Int) U51 { return U51.cast(u ^ U51(o)) }

// Shr returns u>>o reduced to 51 bits.
func (u U51) Shr[Int Integer](o Int) U51 { return U51.cast(u >> o) }

// Shl returns u<<o reduced to 51 bits.
func (u U51) Shl[Int Integer](o Int) U51 { return U51.cast(u << o) }

// Not returns bitwise complement of u reduced to 51 bits.
func (u U51) Not() U51 { return U51.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U51) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U51) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U51 value.
func (u U51) Signed() I51 { return I51.cast(I51(u)) }

// Clamp returns value saturated into the representable range of U51.
func (u U51) Clamp[Int Integer](value Int) U51 {
	return U51(min(uint64(max(value, 0)), 0x7ffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U51) Clip(bits int) U51 {
	m := U51(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U51) Bit(index int) U51 {
	if index < 0 {
		index = 51 + index
	}
	return (u >> U51(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U51) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 51 + index
	}
	bit := U51(1) << U51(index)
	*u = U51.cast((*u &^ bit) | ((U51(v) & 1) << U51(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U51) Bits(lo, hi int) U51 {
	p := 51
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U51((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U51(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U51) SetBits[Int Integer](lo, hi int, v Int) {
	p := 51
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U51((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U51.cast((*u &^ mask) | ((U51(v) << U51(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U51) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 51 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U51) At(lo int, hi ...int) Range[U51] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 51 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 51 + last
		}
	}
	return Range[U51]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 13}
}

// Byte returns the byte at index idx.
func (u U51) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U51) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 51 + lo
	}
	mask := U51(uint64(0xff) << lo)
	*u = U51.cast((*u &^ mask) | ((U51(v) << uint(lo)) & mask))
}

// I51 is an 51-bit signed integer in two's complement.
type I51 int64

// AsI51 returns a I51 representing v reduced to 51 bits.
func AsI51[Int Integer](v Int) I51 { return I51.cast(I51(v)) }

func (I51) nbits() int           { return 51 }
func (I51) width() (w [51]uint8) { return }
func (i I51) cast() I51          { return i << 13 >> 13 }

// Set assigns v reduced to 51 bits to u.
func (i *I51) Set[Int Integer](v Int) I51 { *i = I51(v).cast(); return *i }

// Add returns i+o reduced to 51 bits.
func (i I51) Add[Int Integer](o Int) I51 { return I51.cast(i + I51(o)) }

// Sub returns i-o reduced to 51 bits.
func (i I51) Sub[Int Integer](o Int) I51 { return I51.cast(i - I51(o)) }

// Inc returns i+1 reduced to 51 bits.
func (i I51) Inc() I51 { return I51.cast(i + 1) }

// Dec returns i-1 reduced to 51 bits.
func (i I51) Dec() I51 { return I51.cast(i - 1) }

// Mul returns i*o reduced to 51 bits.
func (i I51) Mul[Int Integer](o Int) I51 { return I51.cast(i * I51(o)) }

// Div returns i divided by o.
func (i I51) Div(o I51) I51 { return I51.cast(i / o) }

// Mod returns i modulo o.
func (i I51) Mod(o I51) I51 { return I51.cast(i % o) }

// And returns i&o reduced to 51 bits.
func (i I51) And[Int Integer](o Int) I51 { return I51.cast(i & I51(o)) }

// Or returns i|o reduced to 51 bits.
func (i I51) Or[Int Integer](o Int) I51 { return I51.cast(i | I51(o)) }

// Xor returns i^o reduced to 51 bits.
func (i I51) Xor[Int Integer](o Int) I51 { return I51.cast(i ^ I51(o)) }

// Shr returns i>>o reduced to 51 bits.
func (i I51) Shr[Int Integer](o Int) I51 { return I51.cast(i >> o) }

// Shl returns i<<o reduced to 51 bits.
func (i I51) Shl[Int Integer](o Int) I51 { return I51.cast(i << o) }

// Not returns bitwise complement of i reduced to 51 bits.
func (i I51) Not() I51 { return I51.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I51) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I51) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U51 bit pattern.
func (i I51) Unsigned() U51 { return U51.cast(U51(i)) }

// Clamp returns value saturated into the representable range of I51.
func (i I51) Clamp[Int Integer](value Int) I51 {
	if value < 0 {
		return I51(max(int64(value), -1125899906842624))
	}
	return I51(min(uint64(value), 0x3ffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 51 bits.
func (i I51) Clip(bits int) I51 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I51(uint64(i)&m^b) - I51(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I51) Bit(index int) I51 {
	if index < 0 {
		index = 51 + index
	}
	return (i >> I51(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I51) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 51 + index
	}
	bit := I51(1) << I51(index)
	*i = I51.cast((*i &^ bit) | ((I51(v) & 1) << I51(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I51) Bits(lo, hi int) I51 {
	p := 51
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I51((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I51(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I51) SetBits[Int Integer](lo, hi int, v Int) {
	p := 51
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I51((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I51.cast((*i &^ mask) | ((I51(v) << I51(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I51) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 51 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I51) At(lo int, hi ...int) Range[I51] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 51 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 51 + last
		}
	}
	return Range[I51]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 13}
}

// Byte returns the byte at index idx.
func (i I51) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I51) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 51 + lo
	}
	mask := I51(uint64(0xff) << lo)
	*i = I51.cast((*i &^ mask) | ((I51(v) << uint(lo)) & mask))
}

// U52 is an 52-bit unsigned integer.
type U52 uint64

// AsU52 returns a U52 representing v reduced to 52 bits.
func AsU52[Int Integer](v Int) U52 { return U52.cast(U52(v)) }

func (U52) nbits() int           { return 52 }
func (U52) width() (w [52]uint8) { return }
func (u U52) mask() U52          { return 0xfffffffffffff }
func (u U52) cast() U52          { return u & u.mask() }

// Set assigns v reduced to 52 bits to u.
func (u *U52) Set[Int Integer](v Int) U52 { *u = U52(v).cast(); return *u }

// Add returns u+o reduced to 52 bits.
func (u U52) Add[Int Integer](o Int) U52 { return U52.cast(u + U52(o)) }

// Sub returns u-o reduced to 52 bits.
func (u U52) Sub[Int Integer](o Int) U52 { return U52.cast(u - U52(o)) }

// Inc returns u+1 reduced to 52 bits.
func (u U52) Inc() U52 { return U52.cast(u + 1) }

// Dec returns u-1 reduced to 52 bits.
func (u U52) Dec() U52 { return U52.cast(u - 1) }

// Mul returns u*o reduced to 52 bits.
func (u U52) Mul[Int Integer](o Int) U52 { return U52.cast(u * U52(o)) }

// Div returns u divided by o.
func (u U52) Div(o U52) U52 { return U52.cast(u / o) }

// Mod returns u modulo o.
func (u U52) Mod(o U52) U52 { return U52.cast(u % o) }

// And returns u&o reduced to 52 bits.
func (u U52) And[Int Integer](o Int) U52 { return U52.cast(u & U52(o)) }

// Or returns u|o reduced to 52 bits.
func (u U52) Or[Int Integer](o Int) U52 { return U52.cast(u | U52(o)) }

// Xor returns u^o reduced to 52 bits.
func (u U52) Xor[Int Integer](o Int) U52 { return U52.cast(u ^ U52(o)) }

// Shr returns u>>o reduced to 52 bits.
func (u U52) Shr[Int Integer](o Int) U52 { return U52.cast(u >> o) }

// Shl returns u<<o reduced to 52 bits.
func (u U52) Shl[Int Integer](o Int) U52 { return U52.cast(u << o) }

// Not returns bitwise complement of u reduced to 52 bits.
func (u U52) Not() U52 { return U52.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U52) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U52) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U52 value.
func (u U52) Signed() I52 { return I52.cast(I52(u)) }

// Clamp returns value saturated into the representable range of U52.
func (u U52) Clamp[Int Integer](value Int) U52 {
	return U52(min(uint64(max(value, 0)), 0xfffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U52) Clip(bits int) U52 {
	m := U52(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U52) Bit(index int) U52 {
	if index < 0 {
		index = 52 + index
	}
	return (u >> U52(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U52) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 52 + index
	}
	bit := U52(1) << U52(index)
	*u = U52.cast((*u &^ bit) | ((U52(v) & 1) << U52(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U52) Bits(lo, hi int) U52 {
	p := 52
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U52((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U52(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U52) SetBits[Int Integer](lo, hi int, v Int) {
	p := 52
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U52((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U52.cast((*u &^ mask) | ((U52(v) << U52(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U52) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 52 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U52) At(lo int, hi ...int) Range[U52] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 52 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 52 + last
		}
	}
	return Range[U52]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 12}
}

// Byte returns the byte at index idx.
func (u U52) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U52) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 52 + lo
	}
	mask := U52(uint64(0xff) << lo)
	*u = U52.cast((*u &^ mask) | ((U52(v) << uint(lo)) & mask))
}

// I52 is an 52-bit signed integer in two's complement.
type I52 int64

// AsI52 returns a I52 representing v reduced to 52 bits.
func AsI52[Int Integer](v Int) I52 { return I52.cast(I52(v)) }

func (I52) nbits() int           { return 52 }
func (I52) width() (w [52]uint8) { return }
func (i I52) cast() I52          { return i << 12 >> 12 }

// Set assigns v reduced to 52 bits to u.
func (i *I52) Set[Int Integer](v Int) I52 { *i = I52(v).cast(); return *i }

// Add returns i+o reduced to 52 bits.
func (i I52) Add[Int Integer](o Int) I52 { return I52.cast(i + I52(o)) }

// Sub returns i-o reduced to 52 bits.
func (i I52) Sub[Int Integer](o Int) I52 { return I52.cast(i - I52(o)) }

// Inc returns i+1 reduced to 52 bits.
func (i I52) Inc() I52 { return I52.cast(i + 1) }

// Dec returns i-1 reduced to 52 bits.
func (i I52) Dec() I52 { return I52.cast(i - 1) }

// Mul returns i*o reduced to 52 bits.
func (i I52) Mul[Int Integer](o Int) I52 { return I52.cast(i * I52(o)) }

// Div returns i divided by o.
func (i I52) Div(o I52) I52 { return I52.cast(i / o) }

// Mod returns i modulo o.
func (i I52) Mod(o I52) I52 { return I52.cast(i % o) }

// And returns i&o reduced to 52 bits.
func (i I52) And[Int Integer](o Int) I52 { return I52.cast(i & I52(o)) }

// Or returns i|o reduced to 52 bits.
func (i I52) Or[Int Integer](o Int) I52 { return I52.cast(i | I52(o)) }

// Xor returns i^o reduced to 52 bits.
func (i I52) Xor[Int Integer](o Int) I52 { return I52.cast(i ^ I52(o)) }

// Shr returns i>>o reduced to 52 bits.
func (i I52) Shr[Int Integer](o Int) I52 { return I52.cast(i >> o) }

// Shl returns i<<o reduced to 52 bits.
func (i I52) Shl[Int Integer](o Int) I52 { return I52.cast(i << o) }

// Not returns bitwise complement of i reduced to 52 bits.
func (i I52) Not() I52 { return I52.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I52) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I52) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U52 bit pattern.
func (i I52) Unsigned() U52 { return U52.cast(U52(i)) }

// Clamp returns value saturated into the representable range of I52.
func (i I52) Clamp[Int Integer](value Int) I52 {
	if value < 0 {
		return I52(max(int64(value), -2251799813685248))
	}
	return I52(min(uint64(value), 0x7ffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 52 bits.
func (i I52) Clip(bits int) I52 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I52(uint64(i)&m^b) - I52(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I52) Bit(index int) I52 {
	if index < 0 {
		index = 52 + index
	}
	return (i >> I52(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I52) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 52 + index
	}
	bit := I52(1) << I52(index)
	*i = I52.cast((*i &^ bit) | ((I52(v) & 1) << I52(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I52) Bits(lo, hi int) I52 {
	p := 52
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I52((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I52(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I52) SetBits[Int Integer](lo, hi int, v Int) {
	p := 52
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I52((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I52.cast((*i &^ mask) | ((I52(v) << I52(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I52) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 52 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I52) At(lo int, hi ...int) Range[I52] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 52 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 52 + last
		}
	}
	return Range[I52]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 12}
}

// Byte returns the byte at index idx.
func (i I52) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I52) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 52 + lo
	}
	mask := I52(uint64(0xff) << lo)
	*i = I52.cast((*i &^ mask) | ((I52(v) << uint(lo)) & mask))
}

// U53 is an 53-bit unsigned integer.
type U53 uint64

// AsU53 returns a U53 representing v reduced to 53 bits.
func AsU53[Int Integer](v Int) U53 { return U53.cast(U53(v)) }

func (U53) nbits() int           { return 53 }
func (U53) width() (w [53]uint8) { return }
func (u U53) mask() U53          { return 0x1fffffffffffff }
func (u U53) cast() U53          { return u & u.mask() }

// Set assigns v reduced to 53 bits to u.
func (u *U53) Set[Int Integer](v Int) U53 { *u = U53(v).cast(); return *u }

// Add returns u+o reduced to 53 bits.
func (u U53) Add[Int Integer](o Int) U53 { return U53.cast(u + U53(o)) }

// Sub returns u-o reduced to 53 bits.
func (u U53) Sub[Int Integer](o Int) U53 { return U53.cast(u - U53(o)) }

// Inc returns u+1 reduced to 53 bits.
func (u U53) Inc() U53 { return U53.cast(u + 1) }

// Dec returns u-1 reduced to 53 bits.
func (u U53) Dec() U53 { return U53.cast(u - 1) }

// Mul returns u*o reduced to 53 bits.
func (u U53) Mul[Int Integer](o Int) U53 { return U53.cast(u * U53(o)) }

// Div returns u divided by o.
func (u U53) Div(o U53) U53 { return U53.cast(u / o) }

// Mod returns u modulo o.
func (u U53) Mod(o U53) U53 { return U53.cast(u % o) }

// And returns u&o reduced to 53 bits.
func (u U53) And[Int Integer](o Int) U53 { return U53.cast(u & U53(o)) }

// Or returns u|o reduced to 53 bits.
func (u U53) Or[Int Integer](o Int) U53 { return U53.cast(u | U53(o)) }

// Xor returns u^o reduced to 53 bits.
func (u U53) Xor[Int Integer](o Int) U53 { return U53.cast(u ^ U53(o)) }

// Shr returns u>>o reduced to 53 bits.
func (u U53) Shr[Int Integer](o Int) U53 { return U53.cast(u >> o) }

// Shl returns u<<o reduced to 53 bits.
func (u U53) Shl[Int Integer](o Int) U53 { return U53.cast(u << o) }

// Not returns bitwise complement of u reduced to 53 bits.
func (u U53) Not() U53 { return U53.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U53) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U53) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U53 value.
func (u U53) Signed() I53 { return I53.cast(I53(u)) }

// Clamp returns value saturated into the representable range of U53.
func (u U53) Clamp[Int Integer](value Int) U53 {
	return U53(min(uint64(max(value, 0)), 0x1fffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U53) Clip(bits int) U53 {
	m := U53(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U53) Bit(index int) U53 {
	if index < 0 {
		index = 53 + index
	}
	return (u >> U53(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U53) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 53 + index
	}
	bit := U53(1) << U53(index)
	*u = U53.cast((*u &^ bit) | ((U53(v) & 1) << U53(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U53) Bits(lo, hi int) U53 {
	p := 53
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U53((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U53(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U53) SetBits[Int Integer](lo, hi int, v Int) {
	p := 53
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U53((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U53.cast((*u &^ mask) | ((U53(v) << U53(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U53) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 53 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U53) At(lo int, hi ...int) Range[U53] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 53 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 53 + last
		}
	}
	return Range[U53]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 11}
}

// Byte returns the byte at index idx.
func (u U53) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U53) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 53 + lo
	}
	mask := U53(uint64(0xff) << lo)
	*u = U53.cast((*u &^ mask) | ((U53(v) << uint(lo)) & mask))
}

// I53 is an 53-bit signed integer in two's complement.
type I53 int64

// AsI53 returns a I53 representing v reduced to 53 bits.
func AsI53[Int Integer](v Int) I53 { return I53.cast(I53(v)) }

func (I53) nbits() int           { return 53 }
func (I53) width() (w [53]uint8) { return }
func (i I53) cast() I53          { return i << 11 >> 11 }

// Set assigns v reduced to 53 bits to u.
func (i *I53) Set[Int Integer](v Int) I53 { *i = I53(v).cast(); return *i }

// Add returns i+o reduced to 53 bits.
func (i I53) Add[Int Integer](o Int) I53 { return I53.cast(i + I53(o)) }

// Sub returns i-o reduced to 53 bits.
func (i I53) Sub[Int Integer](o Int) I53 { return I53.cast(i - I53(o)) }

// Inc returns i+1 reduced to 53 bits.
func (i I53) Inc() I53 { return I53.cast(i + 1) }

// Dec returns i-1 reduced to 53 bits.
func (i I53) Dec() I53 { return I53.cast(i - 1) }

// Mul returns i*o reduced to 53 bits.
func (i I53) Mul[Int Integer](o Int) I53 { return I53.cast(i * I53(o)) }

// Div returns i divided by o.
func (i I53) Div(o I53) I53 { return I53.cast(i / o) }

// Mod returns i modulo o.
func (i I53) Mod(o I53) I53 { return I53.cast(i % o) }

// And returns i&o reduced to 53 bits.
func (i I53) And[Int Integer](o Int) I53 { return I53.cast(i & I53(o)) }

// Or returns i|o reduced to 53 bits.
func (i I53) Or[Int Integer](o Int) I53 { return I53.cast(i | I53(o)) }

// Xor returns i^o reduced to 53 bits.
func (i I53) Xor[Int Integer](o Int) I53 { return I53.cast(i ^ I53(o)) }

// Shr returns i>>o reduced to 53 bits.
func (i I53) Shr[Int Integer](o Int) I53 { return I53.cast(i >> o) }

// Shl returns i<<o reduced to 53 bits.
func (i I53) Shl[Int Integer](o Int) I53 { return I53.cast(i << o) }

// Not returns bitwise complement of i reduced to 53 bits.
func (i I53) Not() I53 { return I53.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I53) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I53) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U53 bit pattern.
func (i I53) Unsigned() U53 { return U53.cast(U53(i)) }

// Clamp returns value saturated into the representable range of I53.
func (i I53) Clamp[Int Integer](value Int) I53 {
	if value < 0 {
		return I53(max(int64(value), -4503599627370496))
	}
	return I53(min(uint64(value), 0xfffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 53 bits.
func (i I53) Clip(bits int) I53 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I53(uint64(i)&m^b) - I53(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I53) Bit(index int) I53 {
	if index < 0 {
		index = 53 + index
	}
	return (i >> I53(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I53) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 53 + index
	}
	bit := I53(1) << I53(index)
	*i = I53.cast((*i &^ bit) | ((I53(v) & 1) << I53(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I53) Bits(lo, hi int) I53 {
	p := 53
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I53((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I53(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I53) SetBits[Int Integer](lo, hi int, v Int) {
	p := 53
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I53((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I53.cast((*i &^ mask) | ((I53(v) << I53(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I53) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 53 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I53) At(lo int, hi ...int) Range[I53] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 53 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 53 + last
		}
	}
	return Range[I53]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 11}
}

// Byte returns the byte at index idx.
func (i I53) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I53) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 53 + lo
	}
	mask := I53(uint64(0xff) << lo)
	*i = I53.cast((*i &^ mask) | ((I53(v) << uint(lo)) & mask))
}

// U54 is an 54-bit unsigned integer.
type U54 uint64

// AsU54 returns a U54 representing v reduced to 54 bits.
func AsU54[Int Integer](v Int) U54 { return U54.cast(U54(v)) }

func (U54) nbits() int           { return 54 }
func (U54) width() (w [54]uint8) { return }
func (u U54) mask() U54          { return 0x3fffffffffffff }
func (u U54) cast() U54          { return u & u.mask() }

// Set assigns v reduced to 54 bits to u.
func (u *U54) Set[Int Integer](v Int) U54 { *u = U54(v).cast(); return *u }

// Add returns u+o reduced to 54 bits.
func (u U54) Add[Int Integer](o Int) U54 { return U54.cast(u + U54(o)) }

// Sub returns u-o reduced to 54 bits.
func (u U54) Sub[Int Integer](o Int) U54 { return U54.cast(u - U54(o)) }

// Inc returns u+1 reduced to 54 bits.
func (u U54) Inc() U54 { return U54.cast(u + 1) }

// Dec returns u-1 reduced to 54 bits.
func (u U54) Dec() U54 { return U54.cast(u - 1) }

// Mul returns u*o reduced to 54 bits.
func (u U54) Mul[Int Integer](o Int) U54 { return U54.cast(u * U54(o)) }

// Div returns u divided by o.
func (u U54) Div(o U54) U54 { return U54.cast(u / o) }

// Mod returns u modulo o.
func (u U54) Mod(o U54) U54 { return U54.cast(u % o) }

// And returns u&o reduced to 54 bits.
func (u U54) And[Int Integer](o Int) U54 { return U54.cast(u & U54(o)) }

// Or returns u|o reduced to 54 bits.
func (u U54) Or[Int Integer](o Int) U54 { return U54.cast(u | U54(o)) }

// Xor returns u^o reduced to 54 bits.
func (u U54) Xor[Int Integer](o Int) U54 { return U54.cast(u ^ U54(o)) }

// Shr returns u>>o reduced to 54 bits.
func (u U54) Shr[Int Integer](o Int) U54 { return U54.cast(u >> o) }

// Shl returns u<<o reduced to 54 bits.
func (u U54) Shl[Int Integer](o Int) U54 { return U54.cast(u << o) }

// Not returns bitwise complement of u reduced to 54 bits.
func (u U54) Not() U54 { return U54.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U54) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U54) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U54 value.
func (u U54) Signed() I54 { return I54.cast(I54(u)) }

// Clamp returns value saturated into the representable range of U54.
func (u U54) Clamp[Int Integer](value Int) U54 {
	return U54(min(uint64(max(value, 0)), 0x3fffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U54) Clip(bits int) U54 {
	m := U54(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U54) Bit(index int) U54 {
	if index < 0 {
		index = 54 + index
	}
	return (u >> U54(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U54) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 54 + index
	}
	bit := U54(1) << U54(index)
	*u = U54.cast((*u &^ bit) | ((U54(v) & 1) << U54(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U54) Bits(lo, hi int) U54 {
	p := 54
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U54((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U54(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U54) SetBits[Int Integer](lo, hi int, v Int) {
	p := 54
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U54((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U54.cast((*u &^ mask) | ((U54(v) << U54(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U54) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 54 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U54) At(lo int, hi ...int) Range[U54] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 54 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 54 + last
		}
	}
	return Range[U54]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 10}
}

// Byte returns the byte at index idx.
func (u U54) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U54) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 54 + lo
	}
	mask := U54(uint64(0xff) << lo)
	*u = U54.cast((*u &^ mask) | ((U54(v) << uint(lo)) & mask))
}

// I54 is an 54-bit signed integer in two's complement.
type I54 int64

// AsI54 returns a I54 representing v reduced to 54 bits.
func AsI54[Int Integer](v Int) I54 { return I54.cast(I54(v)) }

func (I54) nbits() int           { return 54 }
func (I54) width() (w [54]uint8) { return }
func (i I54) cast() I54          { return i << 10 >> 10 }

// Set assigns v reduced to 54 bits to u.
func (i *I54) Set[Int Integer](v Int) I54 { *i = I54(v).cast(); return *i }

// Add returns i+o reduced to 54 bits.
func (i I54) Add[Int Integer](o Int) I54 { return I54.cast(i + I54(o)) }

// Sub returns i-o reduced to 54 bits.
func (i I54) Sub[Int Integer](o Int) I54 { return I54.cast(i - I54(o)) }

// Inc returns i+1 reduced to 54 bits.
func (i I54) Inc() I54 { return I54.cast(i + 1) }

// Dec returns i-1 reduced to 54 bits.
func (i I54) Dec() I54 { return I54.cast(i - 1) }

// Mul returns i*o reduced to 54 bits.
func (i I54) Mul[Int Integer](o Int) I54 { return I54.cast(i * I54(o)) }

// Div returns i divided by o.
func (i I54) Div(o I54) I54 { return I54.cast(i / o) }

// Mod returns i modulo o.
func (i I54) Mod(o I54) I54 { return I54.cast(i % o) }

// And returns i&o reduced to 54 bits.
func (i I54) And[Int Integer](o Int) I54 { return I54.cast(i & I54(o)) }

// Or returns i|o reduced to 54 bits.
func (i I54) Or[Int Integer](o Int) I54 { return I54.cast(i | I54(o)) }

// Xor returns i^o reduced to 54 bits.
func (i I54) Xor[Int Integer](o Int) I54 { return I54.cast(i ^ I54(o)) }

// Shr returns i>>o reduced to 54 bits.
func (i I54) Shr[Int Integer](o Int) I54 { return I54.cast(i >> o) }

// Shl returns i<<o reduced to 54 bits.
func (i I54) Shl[Int Integer](o Int) I54 { return I54.cast(i << o) }

// Not returns bitwise complement of i reduced to 54 bits.
func (i I54) Not() I54 { return I54.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I54) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I54) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U54 bit pattern.
func (i I54) Unsigned() U54 { return U54.cast(U54(i)) }

// Clamp returns value saturated into the representable range of I54.
func (i I54) Clamp[Int Integer](value Int) I54 {
	if value < 0 {
		return I54(max(int64(value), -9007199254740992))
	}
	return I54(min(uint64(value), 0x1fffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 54 bits.
func (i I54) Clip(bits int) I54 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I54(uint64(i)&m^b) - I54(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I54) Bit(index int) I54 {
	if index < 0 {
		index = 54 + index
	}
	return (i >> I54(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I54) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 54 + index
	}
	bit := I54(1) << I54(index)
	*i = I54.cast((*i &^ bit) | ((I54(v) & 1) << I54(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I54) Bits(lo, hi int) I54 {
	p := 54
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I54((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I54(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I54) SetBits[Int Integer](lo, hi int, v Int) {
	p := 54
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I54((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I54.cast((*i &^ mask) | ((I54(v) << I54(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I54) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 54 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I54) At(lo int, hi ...int) Range[I54] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 54 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 54 + last
		}
	}
	return Range[I54]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 10}
}

// Byte returns the byte at index idx.
func (i I54) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I54) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 54 + lo
	}
	mask := I54(uint64(0xff) << lo)
	*i = I54.cast((*i &^ mask) | ((I54(v) << uint(lo)) & mask))
}

// U55 is an 55-bit unsigned integer.
type U55 uint64

// AsU55 returns a U55 representing v reduced to 55 bits.
func AsU55[Int Integer](v Int) U55 { return U55.cast(U55(v)) }

func (U55) nbits() int           { return 55 }
func (U55) width() (w [55]uint8) { return }
func (u U55) mask() U55          { return 0x7fffffffffffff }
func (u U55) cast() U55          { return u & u.mask() }

// Set assigns v reduced to 55 bits to u.
func (u *U55) Set[Int Integer](v Int) U55 { *u = U55(v).cast(); return *u }

// Add returns u+o reduced to 55 bits.
func (u U55) Add[Int Integer](o Int) U55 { return U55.cast(u + U55(o)) }

// Sub returns u-o reduced to 55 bits.
func (u U55) Sub[Int Integer](o Int) U55 { return U55.cast(u - U55(o)) }

// Inc returns u+1 reduced to 55 bits.
func (u U55) Inc() U55 { return U55.cast(u + 1) }

// Dec returns u-1 reduced to 55 bits.
func (u U55) Dec() U55 { return U55.cast(u - 1) }

// Mul returns u*o reduced to 55 bits.
func (u U55) Mul[Int Integer](o Int) U55 { return U55.cast(u * U55(o)) }

// Div returns u divided by o.
func (u U55) Div(o U55) U55 { return U55.cast(u / o) }

// Mod returns u modulo o.
func (u U55) Mod(o U55) U55 { return U55.cast(u % o) }

// And returns u&o reduced to 55 bits.
func (u U55) And[Int Integer](o Int) U55 { return U55.cast(u & U55(o)) }

// Or returns u|o reduced to 55 bits.
func (u U55) Or[Int Integer](o Int) U55 { return U55.cast(u | U55(o)) }

// Xor returns u^o reduced to 55 bits.
func (u U55) Xor[Int Integer](o Int) U55 { return U55.cast(u ^ U55(o)) }

// Shr returns u>>o reduced to 55 bits.
func (u U55) Shr[Int Integer](o Int) U55 { return U55.cast(u >> o) }

// Shl returns u<<o reduced to 55 bits.
func (u U55) Shl[Int Integer](o Int) U55 { return U55.cast(u << o) }

// Not returns bitwise complement of u reduced to 55 bits.
func (u U55) Not() U55 { return U55.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U55) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U55) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U55 value.
func (u U55) Signed() I55 { return I55.cast(I55(u)) }

// Clamp returns value saturated into the representable range of U55.
func (u U55) Clamp[Int Integer](value Int) U55 {
	return U55(min(uint64(max(value, 0)), 0x7fffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U55) Clip(bits int) U55 {
	m := U55(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U55) Bit(index int) U55 {
	if index < 0 {
		index = 55 + index
	}
	return (u >> U55(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U55) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 55 + index
	}
	bit := U55(1) << U55(index)
	*u = U55.cast((*u &^ bit) | ((U55(v) & 1) << U55(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U55) Bits(lo, hi int) U55 {
	p := 55
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U55((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U55(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U55) SetBits[Int Integer](lo, hi int, v Int) {
	p := 55
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U55((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U55.cast((*u &^ mask) | ((U55(v) << U55(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U55) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 55 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U55) At(lo int, hi ...int) Range[U55] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 55 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 55 + last
		}
	}
	return Range[U55]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 9}
}

// Byte returns the byte at index idx.
func (u U55) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U55) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 55 + lo
	}
	mask := U55(uint64(0xff) << lo)
	*u = U55.cast((*u &^ mask) | ((U55(v) << uint(lo)) & mask))
}

// I55 is an 55-bit signed integer in two's complement.
type I55 int64

// AsI55 returns a I55 representing v reduced to 55 bits.
func AsI55[Int Integer](v Int) I55 { return I55.cast(I55(v)) }

func (I55) nbits() int           { return 55 }
func (I55) width() (w [55]uint8) { return }
func (i I55) cast() I55          { return i << 9 >> 9 }

// Set assigns v reduced to 55 bits to u.
func (i *I55) Set[Int Integer](v Int) I55 { *i = I55(v).cast(); return *i }

// Add returns i+o reduced to 55 bits.
func (i I55) Add[Int Integer](o Int) I55 { return I55.cast(i + I55(o)) }

// Sub returns i-o reduced to 55 bits.
func (i I55) Sub[Int Integer](o Int) I55 { return I55.cast(i - I55(o)) }

// Inc returns i+1 reduced to 55 bits.
func (i I55) Inc() I55 { return I55.cast(i + 1) }

// Dec returns i-1 reduced to 55 bits.
func (i I55) Dec() I55 { return I55.cast(i - 1) }

// Mul returns i*o reduced to 55 bits.
func (i I55) Mul[Int Integer](o Int) I55 { return I55.cast(i * I55(o)) }

// Div returns i divided by o.
func (i I55) Div(o I55) I55 { return I55.cast(i / o) }

// Mod returns i modulo o.
func (i I55) Mod(o I55) I55 { return I55.cast(i % o) }

// And returns i&o reduced to 55 bits.
func (i I55) And[Int Integer](o Int) I55 { return I55.cast(i & I55(o)) }

// Or returns i|o reduced to 55 bits.
func (i I55) Or[Int Integer](o Int) I55 { return I55.cast(i | I55(o)) }

// Xor returns i^o reduced to 55 bits.
func (i I55) Xor[Int Integer](o Int) I55 { return I55.cast(i ^ I55(o)) }

// Shr returns i>>o reduced to 55 bits.
func (i I55) Shr[Int Integer](o Int) I55 { return I55.cast(i >> o) }

// Shl returns i<<o reduced to 55 bits.
func (i I55) Shl[Int Integer](o Int) I55 { return I55.cast(i << o) }

// Not returns bitwise complement of i reduced to 55 bits.
func (i I55) Not() I55 { return I55.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I55) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I55) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U55 bit pattern.
func (i I55) Unsigned() U55 { return U55.cast(U55(i)) }

// Clamp returns value saturated into the representable range of I55.
func (i I55) Clamp[Int Integer](value Int) I55 {
	if value < 0 {
		return I55(max(int64(value), -18014398509481984))
	}
	return I55(min(uint64(value), 0x3fffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 55 bits.
func (i I55) Clip(bits int) I55 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I55(uint64(i)&m^b) - I55(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I55) Bit(index int) I55 {
	if index < 0 {
		index = 55 + index
	}
	return (i >> I55(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I55) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 55 + index
	}
	bit := I55(1) << I55(index)
	*i = I55.cast((*i &^ bit) | ((I55(v) & 1) << I55(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I55) Bits(lo, hi int) I55 {
	p := 55
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I55((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I55(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I55) SetBits[Int Integer](lo, hi int, v Int) {
	p := 55
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I55((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I55.cast((*i &^ mask) | ((I55(v) << I55(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I55) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 55 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I55) At(lo int, hi ...int) Range[I55] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 55 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 55 + last
		}
	}
	return Range[I55]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 9}
}

// Byte returns the byte at index idx.
func (i I55) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I55) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 55 + lo
	}
	mask := I55(uint64(0xff) << lo)
	*i = I55.cast((*i &^ mask) | ((I55(v) << uint(lo)) & mask))
}

// U56 is an 56-bit unsigned integer.
type U56 uint64

// AsU56 returns a U56 representing v reduced to 56 bits.
func AsU56[Int Integer](v Int) U56 { return U56.cast(U56(v)) }

func (U56) nbits() int           { return 56 }
func (U56) width() (w [56]uint8) { return }
func (u U56) mask() U56          { return 0xffffffffffffff }
func (u U56) cast() U56          { return u & u.mask() }

// Set assigns v reduced to 56 bits to u.
func (u *U56) Set[Int Integer](v Int) U56 { *u = U56(v).cast(); return *u }

// Add returns u+o reduced to 56 bits.
func (u U56) Add[Int Integer](o Int) U56 { return U56.cast(u + U56(o)) }

// Sub returns u-o reduced to 56 bits.
func (u U56) Sub[Int Integer](o Int) U56 { return U56.cast(u - U56(o)) }

// Inc returns u+1 reduced to 56 bits.
func (u U56) Inc() U56 { return U56.cast(u + 1) }

// Dec returns u-1 reduced to 56 bits.
func (u U56) Dec() U56 { return U56.cast(u - 1) }

// Mul returns u*o reduced to 56 bits.
func (u U56) Mul[Int Integer](o Int) U56 { return U56.cast(u * U56(o)) }

// Div returns u divided by o.
func (u U56) Div(o U56) U56 { return U56.cast(u / o) }

// Mod returns u modulo o.
func (u U56) Mod(o U56) U56 { return U56.cast(u % o) }

// And returns u&o reduced to 56 bits.
func (u U56) And[Int Integer](o Int) U56 { return U56.cast(u & U56(o)) }

// Or returns u|o reduced to 56 bits.
func (u U56) Or[Int Integer](o Int) U56 { return U56.cast(u | U56(o)) }

// Xor returns u^o reduced to 56 bits.
func (u U56) Xor[Int Integer](o Int) U56 { return U56.cast(u ^ U56(o)) }

// Shr returns u>>o reduced to 56 bits.
func (u U56) Shr[Int Integer](o Int) U56 { return U56.cast(u >> o) }

// Shl returns u<<o reduced to 56 bits.
func (u U56) Shl[Int Integer](o Int) U56 { return U56.cast(u << o) }

// Not returns bitwise complement of u reduced to 56 bits.
func (u U56) Not() U56 { return U56.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U56) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U56) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U56 value.
func (u U56) Signed() I56 { return I56.cast(I56(u)) }

// Clamp returns value saturated into the representable range of U56.
func (u U56) Clamp[Int Integer](value Int) U56 {
	return U56(min(uint64(max(value, 0)), 0xffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U56) Clip(bits int) U56 {
	m := U56(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U56) Bit(index int) U56 {
	if index < 0 {
		index = 56 + index
	}
	return (u >> U56(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U56) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 56 + index
	}
	bit := U56(1) << U56(index)
	*u = U56.cast((*u &^ bit) | ((U56(v) & 1) << U56(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U56) Bits(lo, hi int) U56 {
	p := 56
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U56((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U56(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U56) SetBits[Int Integer](lo, hi int, v Int) {
	p := 56
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U56((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U56.cast((*u &^ mask) | ((U56(v) << U56(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U56) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 56 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U56) At(lo int, hi ...int) Range[U56] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 56 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 56 + last
		}
	}
	return Range[U56]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 8}
}

// Byte returns the byte at index idx.
func (u U56) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U56) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 56 + lo
	}
	mask := U56(uint64(0xff) << lo)
	*u = U56.cast((*u &^ mask) | ((U56(v) << uint(lo)) & mask))
}

// I56 is an 56-bit signed integer in two's complement.
type I56 int64

// AsI56 returns a I56 representing v reduced to 56 bits.
func AsI56[Int Integer](v Int) I56 { return I56.cast(I56(v)) }

func (I56) nbits() int           { return 56 }
func (I56) width() (w [56]uint8) { return }
func (i I56) cast() I56          { return i << 8 >> 8 }

// Set assigns v reduced to 56 bits to u.
func (i *I56) Set[Int Integer](v Int) I56 { *i = I56(v).cast(); return *i }

// Add returns i+o reduced to 56 bits.
func (i I56) Add[Int Integer](o Int) I56 { return I56.cast(i + I56(o)) }

// Sub returns i-o reduced to 56 bits.
func (i I56) Sub[Int Integer](o Int) I56 { return I56.cast(i - I56(o)) }

// Inc returns i+1 reduced to 56 bits.
func (i I56) Inc() I56 { return I56.cast(i + 1) }

// Dec returns i-1 reduced to 56 bits.
func (i I56) Dec() I56 { return I56.cast(i - 1) }

// Mul returns i*o reduced to 56 bits.
func (i I56) Mul[Int Integer](o Int) I56 { return I56.cast(i * I56(o)) }

// Div returns i divided by o.
func (i I56) Div(o I56) I56 { return I56.cast(i / o) }

// Mod returns i modulo o.
func (i I56) Mod(o I56) I56 { return I56.cast(i % o) }

// And returns i&o reduced to 56 bits.
func (i I56) And[Int Integer](o Int) I56 { return I56.cast(i & I56(o)) }

// Or returns i|o reduced to 56 bits.
func (i I56) Or[Int Integer](o Int) I56 { return I56.cast(i | I56(o)) }

// Xor returns i^o reduced to 56 bits.
func (i I56) Xor[Int Integer](o Int) I56 { return I56.cast(i ^ I56(o)) }

// Shr returns i>>o reduced to 56 bits.
func (i I56) Shr[Int Integer](o Int) I56 { return I56.cast(i >> o) }

// Shl returns i<<o reduced to 56 bits.
func (i I56) Shl[Int Integer](o Int) I56 { return I56.cast(i << o) }

// Not returns bitwise complement of i reduced to 56 bits.
func (i I56) Not() I56 { return I56.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I56) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I56) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U56 bit pattern.
func (i I56) Unsigned() U56 { return U56.cast(U56(i)) }

// Clamp returns value saturated into the representable range of I56.
func (i I56) Clamp[Int Integer](value Int) I56 {
	if value < 0 {
		return I56(max(int64(value), -36028797018963968))
	}
	return I56(min(uint64(value), 0x7fffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 56 bits.
func (i I56) Clip(bits int) I56 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I56(uint64(i)&m^b) - I56(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I56) Bit(index int) I56 {
	if index < 0 {
		index = 56 + index
	}
	return (i >> I56(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I56) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 56 + index
	}
	bit := I56(1) << I56(index)
	*i = I56.cast((*i &^ bit) | ((I56(v) & 1) << I56(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I56) Bits(lo, hi int) I56 {
	p := 56
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I56((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I56(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I56) SetBits[Int Integer](lo, hi int, v Int) {
	p := 56
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I56((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I56.cast((*i &^ mask) | ((I56(v) << I56(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I56) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 56 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I56) At(lo int, hi ...int) Range[I56] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 56 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 56 + last
		}
	}
	return Range[I56]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 8}
}

// Byte returns the byte at index idx.
func (i I56) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I56) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 56 + lo
	}
	mask := I56(uint64(0xff) << lo)
	*i = I56.cast((*i &^ mask) | ((I56(v) << uint(lo)) & mask))
}

// U57 is an 57-bit unsigned integer.
type U57 uint64

// AsU57 returns a U57 representing v reduced to 57 bits.
func AsU57[Int Integer](v Int) U57 { return U57.cast(U57(v)) }

func (U57) nbits() int           { return 57 }
func (U57) width() (w [57]uint8) { return }
func (u U57) mask() U57          { return 0x1ffffffffffffff }
func (u U57) cast() U57          { return u & u.mask() }

// Set assigns v reduced to 57 bits to u.
func (u *U57) Set[Int Integer](v Int) U57 { *u = U57(v).cast(); return *u }

// Add returns u+o reduced to 57 bits.
func (u U57) Add[Int Integer](o Int) U57 { return U57.cast(u + U57(o)) }

// Sub returns u-o reduced to 57 bits.
func (u U57) Sub[Int Integer](o Int) U57 { return U57.cast(u - U57(o)) }

// Inc returns u+1 reduced to 57 bits.
func (u U57) Inc() U57 { return U57.cast(u + 1) }

// Dec returns u-1 reduced to 57 bits.
func (u U57) Dec() U57 { return U57.cast(u - 1) }

// Mul returns u*o reduced to 57 bits.
func (u U57) Mul[Int Integer](o Int) U57 { return U57.cast(u * U57(o)) }

// Div returns u divided by o.
func (u U57) Div(o U57) U57 { return U57.cast(u / o) }

// Mod returns u modulo o.
func (u U57) Mod(o U57) U57 { return U57.cast(u % o) }

// And returns u&o reduced to 57 bits.
func (u U57) And[Int Integer](o Int) U57 { return U57.cast(u & U57(o)) }

// Or returns u|o reduced to 57 bits.
func (u U57) Or[Int Integer](o Int) U57 { return U57.cast(u | U57(o)) }

// Xor returns u^o reduced to 57 bits.
func (u U57) Xor[Int Integer](o Int) U57 { return U57.cast(u ^ U57(o)) }

// Shr returns u>>o reduced to 57 bits.
func (u U57) Shr[Int Integer](o Int) U57 { return U57.cast(u >> o) }

// Shl returns u<<o reduced to 57 bits.
func (u U57) Shl[Int Integer](o Int) U57 { return U57.cast(u << o) }

// Not returns bitwise complement of u reduced to 57 bits.
func (u U57) Not() U57 { return U57.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U57) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U57) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U57 value.
func (u U57) Signed() I57 { return I57.cast(I57(u)) }

// Clamp returns value saturated into the representable range of U57.
func (u U57) Clamp[Int Integer](value Int) U57 {
	return U57(min(uint64(max(value, 0)), 0x1ffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U57) Clip(bits int) U57 {
	m := U57(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U57) Bit(index int) U57 {
	if index < 0 {
		index = 57 + index
	}
	return (u >> U57(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U57) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 57 + index
	}
	bit := U57(1) << U57(index)
	*u = U57.cast((*u &^ bit) | ((U57(v) & 1) << U57(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U57) Bits(lo, hi int) U57 {
	p := 57
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U57((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U57(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U57) SetBits[Int Integer](lo, hi int, v Int) {
	p := 57
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U57((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U57.cast((*u &^ mask) | ((U57(v) << U57(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U57) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 57 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U57) At(lo int, hi ...int) Range[U57] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 57 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 57 + last
		}
	}
	return Range[U57]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (u U57) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U57) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 57 + lo
	}
	mask := U57(uint64(0xff) << lo)
	*u = U57.cast((*u &^ mask) | ((U57(v) << uint(lo)) & mask))
}

// I57 is an 57-bit signed integer in two's complement.
type I57 int64

// AsI57 returns a I57 representing v reduced to 57 bits.
func AsI57[Int Integer](v Int) I57 { return I57.cast(I57(v)) }

func (I57) nbits() int           { return 57 }
func (I57) width() (w [57]uint8) { return }
func (i I57) cast() I57          { return i << 7 >> 7 }

// Set assigns v reduced to 57 bits to u.
func (i *I57) Set[Int Integer](v Int) I57 { *i = I57(v).cast(); return *i }

// Add returns i+o reduced to 57 bits.
func (i I57) Add[Int Integer](o Int) I57 { return I57.cast(i + I57(o)) }

// Sub returns i-o reduced to 57 bits.
func (i I57) Sub[Int Integer](o Int) I57 { return I57.cast(i - I57(o)) }

// Inc returns i+1 reduced to 57 bits.
func (i I57) Inc() I57 { return I57.cast(i + 1) }

// Dec returns i-1 reduced to 57 bits.
func (i I57) Dec() I57 { return I57.cast(i - 1) }

// Mul returns i*o reduced to 57 bits.
func (i I57) Mul[Int Integer](o Int) I57 { return I57.cast(i * I57(o)) }

// Div returns i divided by o.
func (i I57) Div(o I57) I57 { return I57.cast(i / o) }

// Mod returns i modulo o.
func (i I57) Mod(o I57) I57 { return I57.cast(i % o) }

// And returns i&o reduced to 57 bits.
func (i I57) And[Int Integer](o Int) I57 { return I57.cast(i & I57(o)) }

// Or returns i|o reduced to 57 bits.
func (i I57) Or[Int Integer](o Int) I57 { return I57.cast(i | I57(o)) }

// Xor returns i^o reduced to 57 bits.
func (i I57) Xor[Int Integer](o Int) I57 { return I57.cast(i ^ I57(o)) }

// Shr returns i>>o reduced to 57 bits.
func (i I57) Shr[Int Integer](o Int) I57 { return I57.cast(i >> o) }

// Shl returns i<<o reduced to 57 bits.
func (i I57) Shl[Int Integer](o Int) I57 { return I57.cast(i << o) }

// Not returns bitwise complement of i reduced to 57 bits.
func (i I57) Not() I57 { return I57.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I57) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I57) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U57 bit pattern.
func (i I57) Unsigned() U57 { return U57.cast(U57(i)) }

// Clamp returns value saturated into the representable range of I57.
func (i I57) Clamp[Int Integer](value Int) I57 {
	if value < 0 {
		return I57(max(int64(value), -72057594037927936))
	}
	return I57(min(uint64(value), 0xffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 57 bits.
func (i I57) Clip(bits int) I57 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I57(uint64(i)&m^b) - I57(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I57) Bit(index int) I57 {
	if index < 0 {
		index = 57 + index
	}
	return (i >> I57(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I57) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 57 + index
	}
	bit := I57(1) << I57(index)
	*i = I57.cast((*i &^ bit) | ((I57(v) & 1) << I57(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I57) Bits(lo, hi int) I57 {
	p := 57
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I57((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I57(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I57) SetBits[Int Integer](lo, hi int, v Int) {
	p := 57
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I57((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I57.cast((*i &^ mask) | ((I57(v) << I57(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I57) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 57 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I57) At(lo int, hi ...int) Range[I57] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 57 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 57 + last
		}
	}
	return Range[I57]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 7}
}

// Byte returns the byte at index idx.
func (i I57) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I57) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 57 + lo
	}
	mask := I57(uint64(0xff) << lo)
	*i = I57.cast((*i &^ mask) | ((I57(v) << uint(lo)) & mask))
}

// U58 is an 58-bit unsigned integer.
type U58 uint64

// AsU58 returns a U58 representing v reduced to 58 bits.
func AsU58[Int Integer](v Int) U58 { return U58.cast(U58(v)) }

func (U58) nbits() int           { return 58 }
func (U58) width() (w [58]uint8) { return }
func (u U58) mask() U58          { return 0x3ffffffffffffff }
func (u U58) cast() U58          { return u & u.mask() }

// Set assigns v reduced to 58 bits to u.
func (u *U58) Set[Int Integer](v Int) U58 { *u = U58(v).cast(); return *u }

// Add returns u+o reduced to 58 bits.
func (u U58) Add[Int Integer](o Int) U58 { return U58.cast(u + U58(o)) }

// Sub returns u-o reduced to 58 bits.
func (u U58) Sub[Int Integer](o Int) U58 { return U58.cast(u - U58(o)) }

// Inc returns u+1 reduced to 58 bits.
func (u U58) Inc() U58 { return U58.cast(u + 1) }

// Dec returns u-1 reduced to 58 bits.
func (u U58) Dec() U58 { return U58.cast(u - 1) }

// Mul returns u*o reduced to 58 bits.
func (u U58) Mul[Int Integer](o Int) U58 { return U58.cast(u * U58(o)) }

// Div returns u divided by o.
func (u U58) Div(o U58) U58 { return U58.cast(u / o) }

// Mod returns u modulo o.
func (u U58) Mod(o U58) U58 { return U58.cast(u % o) }

// And returns u&o reduced to 58 bits.
func (u U58) And[Int Integer](o Int) U58 { return U58.cast(u & U58(o)) }

// Or returns u|o reduced to 58 bits.
func (u U58) Or[Int Integer](o Int) U58 { return U58.cast(u | U58(o)) }

// Xor returns u^o reduced to 58 bits.
func (u U58) Xor[Int Integer](o Int) U58 { return U58.cast(u ^ U58(o)) }

// Shr returns u>>o reduced to 58 bits.
func (u U58) Shr[Int Integer](o Int) U58 { return U58.cast(u >> o) }

// Shl returns u<<o reduced to 58 bits.
func (u U58) Shl[Int Integer](o Int) U58 { return U58.cast(u << o) }

// Not returns bitwise complement of u reduced to 58 bits.
func (u U58) Not() U58 { return U58.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U58) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U58) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U58 value.
func (u U58) Signed() I58 { return I58.cast(I58(u)) }

// Clamp returns value saturated into the representable range of U58.
func (u U58) Clamp[Int Integer](value Int) U58 {
	return U58(min(uint64(max(value, 0)), 0x3ffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U58) Clip(bits int) U58 {
	m := U58(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U58) Bit(index int) U58 {
	if index < 0 {
		index = 58 + index
	}
	return (u >> U58(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U58) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 58 + index
	}
	bit := U58(1) << U58(index)
	*u = U58.cast((*u &^ bit) | ((U58(v) & 1) << U58(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U58) Bits(lo, hi int) U58 {
	p := 58
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U58((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U58(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U58) SetBits[Int Integer](lo, hi int, v Int) {
	p := 58
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U58((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U58.cast((*u &^ mask) | ((U58(v) << U58(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U58) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 58 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U58) At(lo int, hi ...int) Range[U58] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 58 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 58 + last
		}
	}
	return Range[U58]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (u U58) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U58) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 58 + lo
	}
	mask := U58(uint64(0xff) << lo)
	*u = U58.cast((*u &^ mask) | ((U58(v) << uint(lo)) & mask))
}

// I58 is an 58-bit signed integer in two's complement.
type I58 int64

// AsI58 returns a I58 representing v reduced to 58 bits.
func AsI58[Int Integer](v Int) I58 { return I58.cast(I58(v)) }

func (I58) nbits() int           { return 58 }
func (I58) width() (w [58]uint8) { return }
func (i I58) cast() I58          { return i << 6 >> 6 }

// Set assigns v reduced to 58 bits to u.
func (i *I58) Set[Int Integer](v Int) I58 { *i = I58(v).cast(); return *i }

// Add returns i+o reduced to 58 bits.
func (i I58) Add[Int Integer](o Int) I58 { return I58.cast(i + I58(o)) }

// Sub returns i-o reduced to 58 bits.
func (i I58) Sub[Int Integer](o Int) I58 { return I58.cast(i - I58(o)) }

// Inc returns i+1 reduced to 58 bits.
func (i I58) Inc() I58 { return I58.cast(i + 1) }

// Dec returns i-1 reduced to 58 bits.
func (i I58) Dec() I58 { return I58.cast(i - 1) }

// Mul returns i*o reduced to 58 bits.
func (i I58) Mul[Int Integer](o Int) I58 { return I58.cast(i * I58(o)) }

// Div returns i divided by o.
func (i I58) Div(o I58) I58 { return I58.cast(i / o) }

// Mod returns i modulo o.
func (i I58) Mod(o I58) I58 { return I58.cast(i % o) }

// And returns i&o reduced to 58 bits.
func (i I58) And[Int Integer](o Int) I58 { return I58.cast(i & I58(o)) }

// Or returns i|o reduced to 58 bits.
func (i I58) Or[Int Integer](o Int) I58 { return I58.cast(i | I58(o)) }

// Xor returns i^o reduced to 58 bits.
func (i I58) Xor[Int Integer](o Int) I58 { return I58.cast(i ^ I58(o)) }

// Shr returns i>>o reduced to 58 bits.
func (i I58) Shr[Int Integer](o Int) I58 { return I58.cast(i >> o) }

// Shl returns i<<o reduced to 58 bits.
func (i I58) Shl[Int Integer](o Int) I58 { return I58.cast(i << o) }

// Not returns bitwise complement of i reduced to 58 bits.
func (i I58) Not() I58 { return I58.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I58) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I58) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U58 bit pattern.
func (i I58) Unsigned() U58 { return U58.cast(U58(i)) }

// Clamp returns value saturated into the representable range of I58.
func (i I58) Clamp[Int Integer](value Int) I58 {
	if value < 0 {
		return I58(max(int64(value), -144115188075855872))
	}
	return I58(min(uint64(value), 0x1ffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 58 bits.
func (i I58) Clip(bits int) I58 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I58(uint64(i)&m^b) - I58(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I58) Bit(index int) I58 {
	if index < 0 {
		index = 58 + index
	}
	return (i >> I58(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I58) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 58 + index
	}
	bit := I58(1) << I58(index)
	*i = I58.cast((*i &^ bit) | ((I58(v) & 1) << I58(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I58) Bits(lo, hi int) I58 {
	p := 58
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I58((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I58(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I58) SetBits[Int Integer](lo, hi int, v Int) {
	p := 58
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I58((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I58.cast((*i &^ mask) | ((I58(v) << I58(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I58) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 58 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I58) At(lo int, hi ...int) Range[I58] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 58 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 58 + last
		}
	}
	return Range[I58]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 6}
}

// Byte returns the byte at index idx.
func (i I58) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I58) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 58 + lo
	}
	mask := I58(uint64(0xff) << lo)
	*i = I58.cast((*i &^ mask) | ((I58(v) << uint(lo)) & mask))
}

// U59 is an 59-bit unsigned integer.
type U59 uint64

// AsU59 returns a U59 representing v reduced to 59 bits.
func AsU59[Int Integer](v Int) U59 { return U59.cast(U59(v)) }

func (U59) nbits() int           { return 59 }
func (U59) width() (w [59]uint8) { return }
func (u U59) mask() U59          { return 0x7ffffffffffffff }
func (u U59) cast() U59          { return u & u.mask() }

// Set assigns v reduced to 59 bits to u.
func (u *U59) Set[Int Integer](v Int) U59 { *u = U59(v).cast(); return *u }

// Add returns u+o reduced to 59 bits.
func (u U59) Add[Int Integer](o Int) U59 { return U59.cast(u + U59(o)) }

// Sub returns u-o reduced to 59 bits.
func (u U59) Sub[Int Integer](o Int) U59 { return U59.cast(u - U59(o)) }

// Inc returns u+1 reduced to 59 bits.
func (u U59) Inc() U59 { return U59.cast(u + 1) }

// Dec returns u-1 reduced to 59 bits.
func (u U59) Dec() U59 { return U59.cast(u - 1) }

// Mul returns u*o reduced to 59 bits.
func (u U59) Mul[Int Integer](o Int) U59 { return U59.cast(u * U59(o)) }

// Div returns u divided by o.
func (u U59) Div(o U59) U59 { return U59.cast(u / o) }

// Mod returns u modulo o.
func (u U59) Mod(o U59) U59 { return U59.cast(u % o) }

// And returns u&o reduced to 59 bits.
func (u U59) And[Int Integer](o Int) U59 { return U59.cast(u & U59(o)) }

// Or returns u|o reduced to 59 bits.
func (u U59) Or[Int Integer](o Int) U59 { return U59.cast(u | U59(o)) }

// Xor returns u^o reduced to 59 bits.
func (u U59) Xor[Int Integer](o Int) U59 { return U59.cast(u ^ U59(o)) }

// Shr returns u>>o reduced to 59 bits.
func (u U59) Shr[Int Integer](o Int) U59 { return U59.cast(u >> o) }

// Shl returns u<<o reduced to 59 bits.
func (u U59) Shl[Int Integer](o Int) U59 { return U59.cast(u << o) }

// Not returns bitwise complement of u reduced to 59 bits.
func (u U59) Not() U59 { return U59.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U59) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U59) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U59 value.
func (u U59) Signed() I59 { return I59.cast(I59(u)) }

// Clamp returns value saturated into the representable range of U59.
func (u U59) Clamp[Int Integer](value Int) U59 {
	return U59(min(uint64(max(value, 0)), 0x7ffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U59) Clip(bits int) U59 {
	m := U59(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U59) Bit(index int) U59 {
	if index < 0 {
		index = 59 + index
	}
	return (u >> U59(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U59) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 59 + index
	}
	bit := U59(1) << U59(index)
	*u = U59.cast((*u &^ bit) | ((U59(v) & 1) << U59(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U59) Bits(lo, hi int) U59 {
	p := 59
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U59((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U59(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U59) SetBits[Int Integer](lo, hi int, v Int) {
	p := 59
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U59((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U59.cast((*u &^ mask) | ((U59(v) << U59(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U59) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 59 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U59) At(lo int, hi ...int) Range[U59] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 59 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 59 + last
		}
	}
	return Range[U59]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (u U59) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U59) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 59 + lo
	}
	mask := U59(uint64(0xff) << lo)
	*u = U59.cast((*u &^ mask) | ((U59(v) << uint(lo)) & mask))
}

// I59 is an 59-bit signed integer in two's complement.
type I59 int64

// AsI59 returns a I59 representing v reduced to 59 bits.
func AsI59[Int Integer](v Int) I59 { return I59.cast(I59(v)) }

func (I59) nbits() int           { return 59 }
func (I59) width() (w [59]uint8) { return }
func (i I59) cast() I59          { return i << 5 >> 5 }

// Set assigns v reduced to 59 bits to u.
func (i *I59) Set[Int Integer](v Int) I59 { *i = I59(v).cast(); return *i }

// Add returns i+o reduced to 59 bits.
func (i I59) Add[Int Integer](o Int) I59 { return I59.cast(i + I59(o)) }

// Sub returns i-o reduced to 59 bits.
func (i I59) Sub[Int Integer](o Int) I59 { return I59.cast(i - I59(o)) }

// Inc returns i+1 reduced to 59 bits.
func (i I59) Inc() I59 { return I59.cast(i + 1) }

// Dec returns i-1 reduced to 59 bits.
func (i I59) Dec() I59 { return I59.cast(i - 1) }

// Mul returns i*o reduced to 59 bits.
func (i I59) Mul[Int Integer](o Int) I59 { return I59.cast(i * I59(o)) }

// Div returns i divided by o.
func (i I59) Div(o I59) I59 { return I59.cast(i / o) }

// Mod returns i modulo o.
func (i I59) Mod(o I59) I59 { return I59.cast(i % o) }

// And returns i&o reduced to 59 bits.
func (i I59) And[Int Integer](o Int) I59 { return I59.cast(i & I59(o)) }

// Or returns i|o reduced to 59 bits.
func (i I59) Or[Int Integer](o Int) I59 { return I59.cast(i | I59(o)) }

// Xor returns i^o reduced to 59 bits.
func (i I59) Xor[Int Integer](o Int) I59 { return I59.cast(i ^ I59(o)) }

// Shr returns i>>o reduced to 59 bits.
func (i I59) Shr[Int Integer](o Int) I59 { return I59.cast(i >> o) }

// Shl returns i<<o reduced to 59 bits.
func (i I59) Shl[Int Integer](o Int) I59 { return I59.cast(i << o) }

// Not returns bitwise complement of i reduced to 59 bits.
func (i I59) Not() I59 { return I59.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I59) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I59) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U59 bit pattern.
func (i I59) Unsigned() U59 { return U59.cast(U59(i)) }

// Clamp returns value saturated into the representable range of I59.
func (i I59) Clamp[Int Integer](value Int) I59 {
	if value < 0 {
		return I59(max(int64(value), -288230376151711744))
	}
	return I59(min(uint64(value), 0x3ffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 59 bits.
func (i I59) Clip(bits int) I59 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I59(uint64(i)&m^b) - I59(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I59) Bit(index int) I59 {
	if index < 0 {
		index = 59 + index
	}
	return (i >> I59(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I59) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 59 + index
	}
	bit := I59(1) << I59(index)
	*i = I59.cast((*i &^ bit) | ((I59(v) & 1) << I59(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I59) Bits(lo, hi int) I59 {
	p := 59
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I59((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I59(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I59) SetBits[Int Integer](lo, hi int, v Int) {
	p := 59
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I59((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I59.cast((*i &^ mask) | ((I59(v) << I59(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I59) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 59 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I59) At(lo int, hi ...int) Range[I59] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 59 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 59 + last
		}
	}
	return Range[I59]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 5}
}

// Byte returns the byte at index idx.
func (i I59) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I59) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 59 + lo
	}
	mask := I59(uint64(0xff) << lo)
	*i = I59.cast((*i &^ mask) | ((I59(v) << uint(lo)) & mask))
}

// U60 is an 60-bit unsigned integer.
type U60 uint64

// AsU60 returns a U60 representing v reduced to 60 bits.
func AsU60[Int Integer](v Int) U60 { return U60.cast(U60(v)) }

func (U60) nbits() int           { return 60 }
func (U60) width() (w [60]uint8) { return }
func (u U60) mask() U60          { return 0xfffffffffffffff }
func (u U60) cast() U60          { return u & u.mask() }

// Set assigns v reduced to 60 bits to u.
func (u *U60) Set[Int Integer](v Int) U60 { *u = U60(v).cast(); return *u }

// Add returns u+o reduced to 60 bits.
func (u U60) Add[Int Integer](o Int) U60 { return U60.cast(u + U60(o)) }

// Sub returns u-o reduced to 60 bits.
func (u U60) Sub[Int Integer](o Int) U60 { return U60.cast(u - U60(o)) }

// Inc returns u+1 reduced to 60 bits.
func (u U60) Inc() U60 { return U60.cast(u + 1) }

// Dec returns u-1 reduced to 60 bits.
func (u U60) Dec() U60 { return U60.cast(u - 1) }

// Mul returns u*o reduced to 60 bits.
func (u U60) Mul[Int Integer](o Int) U60 { return U60.cast(u * U60(o)) }

// Div returns u divided by o.
func (u U60) Div(o U60) U60 { return U60.cast(u / o) }

// Mod returns u modulo o.
func (u U60) Mod(o U60) U60 { return U60.cast(u % o) }

// And returns u&o reduced to 60 bits.
func (u U60) And[Int Integer](o Int) U60 { return U60.cast(u & U60(o)) }

// Or returns u|o reduced to 60 bits.
func (u U60) Or[Int Integer](o Int) U60 { return U60.cast(u | U60(o)) }

// Xor returns u^o reduced to 60 bits.
func (u U60) Xor[Int Integer](o Int) U60 { return U60.cast(u ^ U60(o)) }

// Shr returns u>>o reduced to 60 bits.
func (u U60) Shr[Int Integer](o Int) U60 { return U60.cast(u >> o) }

// Shl returns u<<o reduced to 60 bits.
func (u U60) Shl[Int Integer](o Int) U60 { return U60.cast(u << o) }

// Not returns bitwise complement of u reduced to 60 bits.
func (u U60) Not() U60 { return U60.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U60) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U60) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U60 value.
func (u U60) Signed() I60 { return I60.cast(I60(u)) }

// Clamp returns value saturated into the representable range of U60.
func (u U60) Clamp[Int Integer](value Int) U60 {
	return U60(min(uint64(max(value, 0)), 0xfffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U60) Clip(bits int) U60 {
	m := U60(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U60) Bit(index int) U60 {
	if index < 0 {
		index = 60 + index
	}
	return (u >> U60(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U60) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 60 + index
	}
	bit := U60(1) << U60(index)
	*u = U60.cast((*u &^ bit) | ((U60(v) & 1) << U60(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U60) Bits(lo, hi int) U60 {
	p := 60
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U60((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U60(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U60) SetBits[Int Integer](lo, hi int, v Int) {
	p := 60
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U60((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U60.cast((*u &^ mask) | ((U60(v) << U60(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U60) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 60 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U60) At(lo int, hi ...int) Range[U60] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 60 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 60 + last
		}
	}
	return Range[U60]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (u U60) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U60) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 60 + lo
	}
	mask := U60(uint64(0xff) << lo)
	*u = U60.cast((*u &^ mask) | ((U60(v) << uint(lo)) & mask))
}

// I60 is an 60-bit signed integer in two's complement.
type I60 int64

// AsI60 returns a I60 representing v reduced to 60 bits.
func AsI60[Int Integer](v Int) I60 { return I60.cast(I60(v)) }

func (I60) nbits() int           { return 60 }
func (I60) width() (w [60]uint8) { return }
func (i I60) cast() I60          { return i << 4 >> 4 }

// Set assigns v reduced to 60 bits to u.
func (i *I60) Set[Int Integer](v Int) I60 { *i = I60(v).cast(); return *i }

// Add returns i+o reduced to 60 bits.
func (i I60) Add[Int Integer](o Int) I60 { return I60.cast(i + I60(o)) }

// Sub returns i-o reduced to 60 bits.
func (i I60) Sub[Int Integer](o Int) I60 { return I60.cast(i - I60(o)) }

// Inc returns i+1 reduced to 60 bits.
func (i I60) Inc() I60 { return I60.cast(i + 1) }

// Dec returns i-1 reduced to 60 bits.
func (i I60) Dec() I60 { return I60.cast(i - 1) }

// Mul returns i*o reduced to 60 bits.
func (i I60) Mul[Int Integer](o Int) I60 { return I60.cast(i * I60(o)) }

// Div returns i divided by o.
func (i I60) Div(o I60) I60 { return I60.cast(i / o) }

// Mod returns i modulo o.
func (i I60) Mod(o I60) I60 { return I60.cast(i % o) }

// And returns i&o reduced to 60 bits.
func (i I60) And[Int Integer](o Int) I60 { return I60.cast(i & I60(o)) }

// Or returns i|o reduced to 60 bits.
func (i I60) Or[Int Integer](o Int) I60 { return I60.cast(i | I60(o)) }

// Xor returns i^o reduced to 60 bits.
func (i I60) Xor[Int Integer](o Int) I60 { return I60.cast(i ^ I60(o)) }

// Shr returns i>>o reduced to 60 bits.
func (i I60) Shr[Int Integer](o Int) I60 { return I60.cast(i >> o) }

// Shl returns i<<o reduced to 60 bits.
func (i I60) Shl[Int Integer](o Int) I60 { return I60.cast(i << o) }

// Not returns bitwise complement of i reduced to 60 bits.
func (i I60) Not() I60 { return I60.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I60) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I60) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U60 bit pattern.
func (i I60) Unsigned() U60 { return U60.cast(U60(i)) }

// Clamp returns value saturated into the representable range of I60.
func (i I60) Clamp[Int Integer](value Int) I60 {
	if value < 0 {
		return I60(max(int64(value), -576460752303423488))
	}
	return I60(min(uint64(value), 0x7ffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 60 bits.
func (i I60) Clip(bits int) I60 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I60(uint64(i)&m^b) - I60(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I60) Bit(index int) I60 {
	if index < 0 {
		index = 60 + index
	}
	return (i >> I60(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I60) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 60 + index
	}
	bit := I60(1) << I60(index)
	*i = I60.cast((*i &^ bit) | ((I60(v) & 1) << I60(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I60) Bits(lo, hi int) I60 {
	p := 60
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I60((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I60(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I60) SetBits[Int Integer](lo, hi int, v Int) {
	p := 60
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I60((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I60.cast((*i &^ mask) | ((I60(v) << I60(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I60) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 60 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I60) At(lo int, hi ...int) Range[I60] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 60 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 60 + last
		}
	}
	return Range[I60]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 4}
}

// Byte returns the byte at index idx.
func (i I60) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I60) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 60 + lo
	}
	mask := I60(uint64(0xff) << lo)
	*i = I60.cast((*i &^ mask) | ((I60(v) << uint(lo)) & mask))
}

// U61 is an 61-bit unsigned integer.
type U61 uint64

// AsU61 returns a U61 representing v reduced to 61 bits.
func AsU61[Int Integer](v Int) U61 { return U61.cast(U61(v)) }

func (U61) nbits() int           { return 61 }
func (U61) width() (w [61]uint8) { return }
func (u U61) mask() U61          { return 0x1fffffffffffffff }
func (u U61) cast() U61          { return u & u.mask() }

// Set assigns v reduced to 61 bits to u.
func (u *U61) Set[Int Integer](v Int) U61 { *u = U61(v).cast(); return *u }

// Add returns u+o reduced to 61 bits.
func (u U61) Add[Int Integer](o Int) U61 { return U61.cast(u + U61(o)) }

// Sub returns u-o reduced to 61 bits.
func (u U61) Sub[Int Integer](o Int) U61 { return U61.cast(u - U61(o)) }

// Inc returns u+1 reduced to 61 bits.
func (u U61) Inc() U61 { return U61.cast(u + 1) }

// Dec returns u-1 reduced to 61 bits.
func (u U61) Dec() U61 { return U61.cast(u - 1) }

// Mul returns u*o reduced to 61 bits.
func (u U61) Mul[Int Integer](o Int) U61 { return U61.cast(u * U61(o)) }

// Div returns u divided by o.
func (u U61) Div(o U61) U61 { return U61.cast(u / o) }

// Mod returns u modulo o.
func (u U61) Mod(o U61) U61 { return U61.cast(u % o) }

// And returns u&o reduced to 61 bits.
func (u U61) And[Int Integer](o Int) U61 { return U61.cast(u & U61(o)) }

// Or returns u|o reduced to 61 bits.
func (u U61) Or[Int Integer](o Int) U61 { return U61.cast(u | U61(o)) }

// Xor returns u^o reduced to 61 bits.
func (u U61) Xor[Int Integer](o Int) U61 { return U61.cast(u ^ U61(o)) }

// Shr returns u>>o reduced to 61 bits.
func (u U61) Shr[Int Integer](o Int) U61 { return U61.cast(u >> o) }

// Shl returns u<<o reduced to 61 bits.
func (u U61) Shl[Int Integer](o Int) U61 { return U61.cast(u << o) }

// Not returns bitwise complement of u reduced to 61 bits.
func (u U61) Not() U61 { return U61.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U61) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U61) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U61 value.
func (u U61) Signed() I61 { return I61.cast(I61(u)) }

// Clamp returns value saturated into the representable range of U61.
func (u U61) Clamp[Int Integer](value Int) U61 {
	return U61(min(uint64(max(value, 0)), 0x1fffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U61) Clip(bits int) U61 {
	m := U61(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U61) Bit(index int) U61 {
	if index < 0 {
		index = 61 + index
	}
	return (u >> U61(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U61) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 61 + index
	}
	bit := U61(1) << U61(index)
	*u = U61.cast((*u &^ bit) | ((U61(v) & 1) << U61(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U61) Bits(lo, hi int) U61 {
	p := 61
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U61((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U61(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U61) SetBits[Int Integer](lo, hi int, v Int) {
	p := 61
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U61((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U61.cast((*u &^ mask) | ((U61(v) << U61(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U61) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 61 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U61) At(lo int, hi ...int) Range[U61] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 61 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 61 + last
		}
	}
	return Range[U61]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (u U61) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U61) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 61 + lo
	}
	mask := U61(uint64(0xff) << lo)
	*u = U61.cast((*u &^ mask) | ((U61(v) << uint(lo)) & mask))
}

// I61 is an 61-bit signed integer in two's complement.
type I61 int64

// AsI61 returns a I61 representing v reduced to 61 bits.
func AsI61[Int Integer](v Int) I61 { return I61.cast(I61(v)) }

func (I61) nbits() int           { return 61 }
func (I61) width() (w [61]uint8) { return }
func (i I61) cast() I61          { return i << 3 >> 3 }

// Set assigns v reduced to 61 bits to u.
func (i *I61) Set[Int Integer](v Int) I61 { *i = I61(v).cast(); return *i }

// Add returns i+o reduced to 61 bits.
func (i I61) Add[Int Integer](o Int) I61 { return I61.cast(i + I61(o)) }

// Sub returns i-o reduced to 61 bits.
func (i I61) Sub[Int Integer](o Int) I61 { return I61.cast(i - I61(o)) }

// Inc returns i+1 reduced to 61 bits.
func (i I61) Inc() I61 { return I61.cast(i + 1) }

// Dec returns i-1 reduced to 61 bits.
func (i I61) Dec() I61 { return I61.cast(i - 1) }

// Mul returns i*o reduced to 61 bits.
func (i I61) Mul[Int Integer](o Int) I61 { return I61.cast(i * I61(o)) }

// Div returns i divided by o.
func (i I61) Div(o I61) I61 { return I61.cast(i / o) }

// Mod returns i modulo o.
func (i I61) Mod(o I61) I61 { return I61.cast(i % o) }

// And returns i&o reduced to 61 bits.
func (i I61) And[Int Integer](o Int) I61 { return I61.cast(i & I61(o)) }

// Or returns i|o reduced to 61 bits.
func (i I61) Or[Int Integer](o Int) I61 { return I61.cast(i | I61(o)) }

// Xor returns i^o reduced to 61 bits.
func (i I61) Xor[Int Integer](o Int) I61 { return I61.cast(i ^ I61(o)) }

// Shr returns i>>o reduced to 61 bits.
func (i I61) Shr[Int Integer](o Int) I61 { return I61.cast(i >> o) }

// Shl returns i<<o reduced to 61 bits.
func (i I61) Shl[Int Integer](o Int) I61 { return I61.cast(i << o) }

// Not returns bitwise complement of i reduced to 61 bits.
func (i I61) Not() I61 { return I61.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I61) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I61) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U61 bit pattern.
func (i I61) Unsigned() U61 { return U61.cast(U61(i)) }

// Clamp returns value saturated into the representable range of I61.
func (i I61) Clamp[Int Integer](value Int) I61 {
	if value < 0 {
		return I61(max(int64(value), -1152921504606846976))
	}
	return I61(min(uint64(value), 0xfffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 61 bits.
func (i I61) Clip(bits int) I61 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I61(uint64(i)&m^b) - I61(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I61) Bit(index int) I61 {
	if index < 0 {
		index = 61 + index
	}
	return (i >> I61(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I61) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 61 + index
	}
	bit := I61(1) << I61(index)
	*i = I61.cast((*i &^ bit) | ((I61(v) & 1) << I61(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I61) Bits(lo, hi int) I61 {
	p := 61
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I61((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I61(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I61) SetBits[Int Integer](lo, hi int, v Int) {
	p := 61
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I61((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I61.cast((*i &^ mask) | ((I61(v) << I61(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I61) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 61 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I61) At(lo int, hi ...int) Range[I61] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 61 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 61 + last
		}
	}
	return Range[I61]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 3}
}

// Byte returns the byte at index idx.
func (i I61) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I61) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 61 + lo
	}
	mask := I61(uint64(0xff) << lo)
	*i = I61.cast((*i &^ mask) | ((I61(v) << uint(lo)) & mask))
}

// U62 is an 62-bit unsigned integer.
type U62 uint64

// AsU62 returns a U62 representing v reduced to 62 bits.
func AsU62[Int Integer](v Int) U62 { return U62.cast(U62(v)) }

func (U62) nbits() int           { return 62 }
func (U62) width() (w [62]uint8) { return }
func (u U62) mask() U62          { return 0x3fffffffffffffff }
func (u U62) cast() U62          { return u & u.mask() }

// Set assigns v reduced to 62 bits to u.
func (u *U62) Set[Int Integer](v Int) U62 { *u = U62(v).cast(); return *u }

// Add returns u+o reduced to 62 bits.
func (u U62) Add[Int Integer](o Int) U62 { return U62.cast(u + U62(o)) }

// Sub returns u-o reduced to 62 bits.
func (u U62) Sub[Int Integer](o Int) U62 { return U62.cast(u - U62(o)) }

// Inc returns u+1 reduced to 62 bits.
func (u U62) Inc() U62 { return U62.cast(u + 1) }

// Dec returns u-1 reduced to 62 bits.
func (u U62) Dec() U62 { return U62.cast(u - 1) }

// Mul returns u*o reduced to 62 bits.
func (u U62) Mul[Int Integer](o Int) U62 { return U62.cast(u * U62(o)) }

// Div returns u divided by o.
func (u U62) Div(o U62) U62 { return U62.cast(u / o) }

// Mod returns u modulo o.
func (u U62) Mod(o U62) U62 { return U62.cast(u % o) }

// And returns u&o reduced to 62 bits.
func (u U62) And[Int Integer](o Int) U62 { return U62.cast(u & U62(o)) }

// Or returns u|o reduced to 62 bits.
func (u U62) Or[Int Integer](o Int) U62 { return U62.cast(u | U62(o)) }

// Xor returns u^o reduced to 62 bits.
func (u U62) Xor[Int Integer](o Int) U62 { return U62.cast(u ^ U62(o)) }

// Shr returns u>>o reduced to 62 bits.
func (u U62) Shr[Int Integer](o Int) U62 { return U62.cast(u >> o) }

// Shl returns u<<o reduced to 62 bits.
func (u U62) Shl[Int Integer](o Int) U62 { return U62.cast(u << o) }

// Not returns bitwise complement of u reduced to 62 bits.
func (u U62) Not() U62 { return U62.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U62) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U62) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U62 value.
func (u U62) Signed() I62 { return I62.cast(I62(u)) }

// Clamp returns value saturated into the representable range of U62.
func (u U62) Clamp[Int Integer](value Int) U62 {
	return U62(min(uint64(max(value, 0)), 0x3fffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U62) Clip(bits int) U62 {
	m := U62(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U62) Bit(index int) U62 {
	if index < 0 {
		index = 62 + index
	}
	return (u >> U62(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U62) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 62 + index
	}
	bit := U62(1) << U62(index)
	*u = U62.cast((*u &^ bit) | ((U62(v) & 1) << U62(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U62) Bits(lo, hi int) U62 {
	p := 62
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U62((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U62(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U62) SetBits[Int Integer](lo, hi int, v Int) {
	p := 62
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U62((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U62.cast((*u &^ mask) | ((U62(v) << U62(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U62) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 62 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U62) At(lo int, hi ...int) Range[U62] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 62 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 62 + last
		}
	}
	return Range[U62]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (u U62) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U62) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 62 + lo
	}
	mask := U62(uint64(0xff) << lo)
	*u = U62.cast((*u &^ mask) | ((U62(v) << uint(lo)) & mask))
}

// I62 is an 62-bit signed integer in two's complement.
type I62 int64

// AsI62 returns a I62 representing v reduced to 62 bits.
func AsI62[Int Integer](v Int) I62 { return I62.cast(I62(v)) }

func (I62) nbits() int           { return 62 }
func (I62) width() (w [62]uint8) { return }
func (i I62) cast() I62          { return i << 2 >> 2 }

// Set assigns v reduced to 62 bits to u.
func (i *I62) Set[Int Integer](v Int) I62 { *i = I62(v).cast(); return *i }

// Add returns i+o reduced to 62 bits.
func (i I62) Add[Int Integer](o Int) I62 { return I62.cast(i + I62(o)) }

// Sub returns i-o reduced to 62 bits.
func (i I62) Sub[Int Integer](o Int) I62 { return I62.cast(i - I62(o)) }

// Inc returns i+1 reduced to 62 bits.
func (i I62) Inc() I62 { return I62.cast(i + 1) }

// Dec returns i-1 reduced to 62 bits.
func (i I62) Dec() I62 { return I62.cast(i - 1) }

// Mul returns i*o reduced to 62 bits.
func (i I62) Mul[Int Integer](o Int) I62 { return I62.cast(i * I62(o)) }

// Div returns i divided by o.
func (i I62) Div(o I62) I62 { return I62.cast(i / o) }

// Mod returns i modulo o.
func (i I62) Mod(o I62) I62 { return I62.cast(i % o) }

// And returns i&o reduced to 62 bits.
func (i I62) And[Int Integer](o Int) I62 { return I62.cast(i & I62(o)) }

// Or returns i|o reduced to 62 bits.
func (i I62) Or[Int Integer](o Int) I62 { return I62.cast(i | I62(o)) }

// Xor returns i^o reduced to 62 bits.
func (i I62) Xor[Int Integer](o Int) I62 { return I62.cast(i ^ I62(o)) }

// Shr returns i>>o reduced to 62 bits.
func (i I62) Shr[Int Integer](o Int) I62 { return I62.cast(i >> o) }

// Shl returns i<<o reduced to 62 bits.
func (i I62) Shl[Int Integer](o Int) I62 { return I62.cast(i << o) }

// Not returns bitwise complement of i reduced to 62 bits.
func (i I62) Not() I62 { return I62.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I62) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I62) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U62 bit pattern.
func (i I62) Unsigned() U62 { return U62.cast(U62(i)) }

// Clamp returns value saturated into the representable range of I62.
func (i I62) Clamp[Int Integer](value Int) I62 {
	if value < 0 {
		return I62(max(int64(value), -2305843009213693952))
	}
	return I62(min(uint64(value), 0x1fffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 62 bits.
func (i I62) Clip(bits int) I62 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I62(uint64(i)&m^b) - I62(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I62) Bit(index int) I62 {
	if index < 0 {
		index = 62 + index
	}
	return (i >> I62(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I62) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 62 + index
	}
	bit := I62(1) << I62(index)
	*i = I62.cast((*i &^ bit) | ((I62(v) & 1) << I62(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I62) Bits(lo, hi int) I62 {
	p := 62
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I62((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I62(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I62) SetBits[Int Integer](lo, hi int, v Int) {
	p := 62
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I62((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I62.cast((*i &^ mask) | ((I62(v) << I62(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I62) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 62 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I62) At(lo int, hi ...int) Range[I62] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 62 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 62 + last
		}
	}
	return Range[I62]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 2}
}

// Byte returns the byte at index idx.
func (i I62) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I62) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 62 + lo
	}
	mask := I62(uint64(0xff) << lo)
	*i = I62.cast((*i &^ mask) | ((I62(v) << uint(lo)) & mask))
}

// U63 is an 63-bit unsigned integer.
type U63 uint64

// AsU63 returns a U63 representing v reduced to 63 bits.
func AsU63[Int Integer](v Int) U63 { return U63.cast(U63(v)) }

func (U63) nbits() int           { return 63 }
func (U63) width() (w [63]uint8) { return }
func (u U63) mask() U63          { return 0x7fffffffffffffff }
func (u U63) cast() U63          { return u & u.mask() }

// Set assigns v reduced to 63 bits to u.
func (u *U63) Set[Int Integer](v Int) U63 { *u = U63(v).cast(); return *u }

// Add returns u+o reduced to 63 bits.
func (u U63) Add[Int Integer](o Int) U63 { return U63.cast(u + U63(o)) }

// Sub returns u-o reduced to 63 bits.
func (u U63) Sub[Int Integer](o Int) U63 { return U63.cast(u - U63(o)) }

// Inc returns u+1 reduced to 63 bits.
func (u U63) Inc() U63 { return U63.cast(u + 1) }

// Dec returns u-1 reduced to 63 bits.
func (u U63) Dec() U63 { return U63.cast(u - 1) }

// Mul returns u*o reduced to 63 bits.
func (u U63) Mul[Int Integer](o Int) U63 { return U63.cast(u * U63(o)) }

// Div returns u divided by o.
func (u U63) Div(o U63) U63 { return U63.cast(u / o) }

// Mod returns u modulo o.
func (u U63) Mod(o U63) U63 { return U63.cast(u % o) }

// And returns u&o reduced to 63 bits.
func (u U63) And[Int Integer](o Int) U63 { return U63.cast(u & U63(o)) }

// Or returns u|o reduced to 63 bits.
func (u U63) Or[Int Integer](o Int) U63 { return U63.cast(u | U63(o)) }

// Xor returns u^o reduced to 63 bits.
func (u U63) Xor[Int Integer](o Int) U63 { return U63.cast(u ^ U63(o)) }

// Shr returns u>>o reduced to 63 bits.
func (u U63) Shr[Int Integer](o Int) U63 { return U63.cast(u >> o) }

// Shl returns u<<o reduced to 63 bits.
func (u U63) Shl[Int Integer](o Int) U63 { return U63.cast(u << o) }

// Not returns bitwise complement of u reduced to 63 bits.
func (u U63) Not() U63 { return U63.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U63) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U63) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U63 value.
func (u U63) Signed() I63 { return I63.cast(I63(u)) }

// Clamp returns value saturated into the representable range of U63.
func (u U63) Clamp[Int Integer](value Int) U63 {
	return U63(min(uint64(max(value, 0)), 0x7fffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U63) Clip(bits int) U63 {
	m := U63(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U63) Bit(index int) U63 {
	if index < 0 {
		index = 63 + index
	}
	return (u >> U63(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U63) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 63 + index
	}
	bit := U63(1) << U63(index)
	*u = U63.cast((*u &^ bit) | ((U63(v) & 1) << U63(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U63) Bits(lo, hi int) U63 {
	p := 63
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U63((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U63(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U63) SetBits[Int Integer](lo, hi int, v Int) {
	p := 63
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U63((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U63.cast((*u &^ mask) | ((U63(v) << U63(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U63) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 63 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U63) At(lo int, hi ...int) Range[U63] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 63 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 63 + last
		}
	}
	return Range[U63]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (u U63) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U63) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 63 + lo
	}
	mask := U63(uint64(0xff) << lo)
	*u = U63.cast((*u &^ mask) | ((U63(v) << uint(lo)) & mask))
}

// I63 is an 63-bit signed integer in two's complement.
type I63 int64

// AsI63 returns a I63 representing v reduced to 63 bits.
func AsI63[Int Integer](v Int) I63 { return I63.cast(I63(v)) }

func (I63) nbits() int           { return 63 }
func (I63) width() (w [63]uint8) { return }
func (i I63) cast() I63          { return i << 1 >> 1 }

// Set assigns v reduced to 63 bits to u.
func (i *I63) Set[Int Integer](v Int) I63 { *i = I63(v).cast(); return *i }

// Add returns i+o reduced to 63 bits.
func (i I63) Add[Int Integer](o Int) I63 { return I63.cast(i + I63(o)) }

// Sub returns i-o reduced to 63 bits.
func (i I63) Sub[Int Integer](o Int) I63 { return I63.cast(i - I63(o)) }

// Inc returns i+1 reduced to 63 bits.
func (i I63) Inc() I63 { return I63.cast(i + 1) }

// Dec returns i-1 reduced to 63 bits.
func (i I63) Dec() I63 { return I63.cast(i - 1) }

// Mul returns i*o reduced to 63 bits.
func (i I63) Mul[Int Integer](o Int) I63 { return I63.cast(i * I63(o)) }

// Div returns i divided by o.
func (i I63) Div(o I63) I63 { return I63.cast(i / o) }

// Mod returns i modulo o.
func (i I63) Mod(o I63) I63 { return I63.cast(i % o) }

// And returns i&o reduced to 63 bits.
func (i I63) And[Int Integer](o Int) I63 { return I63.cast(i & I63(o)) }

// Or returns i|o reduced to 63 bits.
func (i I63) Or[Int Integer](o Int) I63 { return I63.cast(i | I63(o)) }

// Xor returns i^o reduced to 63 bits.
func (i I63) Xor[Int Integer](o Int) I63 { return I63.cast(i ^ I63(o)) }

// Shr returns i>>o reduced to 63 bits.
func (i I63) Shr[Int Integer](o Int) I63 { return I63.cast(i >> o) }

// Shl returns i<<o reduced to 63 bits.
func (i I63) Shl[Int Integer](o Int) I63 { return I63.cast(i << o) }

// Not returns bitwise complement of i reduced to 63 bits.
func (i I63) Not() I63 { return I63.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I63) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I63) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U63 bit pattern.
func (i I63) Unsigned() U63 { return U63.cast(U63(i)) }

// Clamp returns value saturated into the representable range of I63.
func (i I63) Clamp[Int Integer](value Int) I63 {
	if value < 0 {
		return I63(max(int64(value), -4611686018427387904))
	}
	return I63(min(uint64(value), 0x3fffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 63 bits.
func (i I63) Clip(bits int) I63 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I63(uint64(i)&m^b) - I63(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I63) Bit(index int) I63 {
	if index < 0 {
		index = 63 + index
	}
	return (i >> I63(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I63) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 63 + index
	}
	bit := I63(1) << I63(index)
	*i = I63.cast((*i &^ bit) | ((I63(v) & 1) << I63(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I63) Bits(lo, hi int) I63 {
	p := 63
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I63((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I63(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I63) SetBits[Int Integer](lo, hi int, v Int) {
	p := 63
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I63((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I63.cast((*i &^ mask) | ((I63(v) << I63(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I63) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 63 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I63) At(lo int, hi ...int) Range[I63] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 63 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 63 + last
		}
	}
	return Range[I63]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 1}
}

// Byte returns the byte at index idx.
func (i I63) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I63) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 63 + lo
	}
	mask := I63(uint64(0xff) << lo)
	*i = I63.cast((*i &^ mask) | ((I63(v) << uint(lo)) & mask))
}

// U64 is an 64-bit unsigned integer.
type U64 uint64

// AsU64 returns a U64 representing v reduced to 64 bits.
func AsU64[Int Integer](v Int) U64 { return U64.cast(U64(v)) }

func (U64) nbits() int           { return 64 }
func (U64) width() (w [64]uint8) { return }
func (u U64) mask() U64          { return 0xffffffffffffffff }
func (u U64) cast() U64          { return u & u.mask() }

// Set assigns v reduced to 64 bits to u.
func (u *U64) Set[Int Integer](v Int) U64 { *u = U64(v).cast(); return *u }

// Add returns u+o reduced to 64 bits.
func (u U64) Add[Int Integer](o Int) U64 { return U64.cast(u + U64(o)) }

// Sub returns u-o reduced to 64 bits.
func (u U64) Sub[Int Integer](o Int) U64 { return U64.cast(u - U64(o)) }

// Inc returns u+1 reduced to 64 bits.
func (u U64) Inc() U64 { return U64.cast(u + 1) }

// Dec returns u-1 reduced to 64 bits.
func (u U64) Dec() U64 { return U64.cast(u - 1) }

// Mul returns u*o reduced to 64 bits.
func (u U64) Mul[Int Integer](o Int) U64 { return U64.cast(u * U64(o)) }

// Div returns u divided by o.
func (u U64) Div(o U64) U64 { return U64.cast(u / o) }

// Mod returns u modulo o.
func (u U64) Mod(o U64) U64 { return U64.cast(u % o) }

// And returns u&o reduced to 64 bits.
func (u U64) And[Int Integer](o Int) U64 { return U64.cast(u & U64(o)) }

// Or returns u|o reduced to 64 bits.
func (u U64) Or[Int Integer](o Int) U64 { return U64.cast(u | U64(o)) }

// Xor returns u^o reduced to 64 bits.
func (u U64) Xor[Int Integer](o Int) U64 { return U64.cast(u ^ U64(o)) }

// Shr returns u>>o reduced to 64 bits.
func (u U64) Shr[Int Integer](o Int) U64 { return U64.cast(u >> o) }

// Shl returns u<<o reduced to 64 bits.
func (u U64) Shl[Int Integer](o Int) U64 { return U64.cast(u << o) }

// Not returns bitwise complement of u reduced to 64 bits.
func (u U64) Not() U64 { return U64.cast(^u) }

// String returns the canonical decimal representation of u.
func (u U64) String() string { return strconv.FormatUint(uint64(u.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting.
func (u U64) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))
}

// Signed returns u interpreted as a signed U64 value.
func (u U64) Signed() I64 { return I64.cast(I64(u)) }

// Clamp returns value saturated into the representable range of U64.
func (u U64) Clamp[Int Integer](value Int) U64 {
	return U64(min(uint64(max(value, 0)), 0xffffffffffffffff))
}

// Clip masks u to a bits-wide low field.
func (u U64) Clip(bits int) U64 {
	m := U64(1<<bits) - 1
	return u & m
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (u U64) Bit(index int) U64 {
	if index < 0 {
		index = 64 + index
	}
	return (u >> U64(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (u *U64) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 64 + index
	}
	bit := U64(1) << U64(index)
	*u = U64.cast((*u &^ bit) | ((U64(v) & 1) << U64(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (u U64) Bits(lo, hi int) U64 {
	p := 64
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U64((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (u & mask) >> U64(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (u *U64) SetBits[Int Integer](lo, hi int, v Int) {
	p := 64
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := U64((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*u = U64.cast((*u &^ mask) | ((U64(v) << U64(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (u U64) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 64 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(u>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (u *U64) At(lo int, hi ...int) Range[U64] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 64 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 64 + last
		}
	}
	return Range[U64]{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (u U64) Byte(index int) U8 { return U8(u.Bits(index*8, index*8+7)) }

// SetByte sets byte index (0 = least significant) to v.
func (u *U64) SetByte[Int Integer](index int, v Int) {
	lo := index * 8
	if lo < 0 {
		lo = 64 + lo
	}
	mask := U64(uint64(0xff) << lo)
	*u = U64.cast((*u &^ mask) | ((U64(v) << uint(lo)) & mask))
}

// I64 is an 64-bit signed integer in two's complement.
type I64 int64

// AsI64 returns a I64 representing v reduced to 64 bits.
func AsI64[Int Integer](v Int) I64 { return I64.cast(I64(v)) }

func (I64) nbits() int           { return 64 }
func (I64) width() (w [64]uint8) { return }
func (i I64) cast() I64          { return i }

// Set assigns v reduced to 64 bits to u.
func (i *I64) Set[Int Integer](v Int) I64 { *i = I64(v).cast(); return *i }

// Add returns i+o reduced to 64 bits.
func (i I64) Add[Int Integer](o Int) I64 { return I64.cast(i + I64(o)) }

// Sub returns i-o reduced to 64 bits.
func (i I64) Sub[Int Integer](o Int) I64 { return I64.cast(i - I64(o)) }

// Inc returns i+1 reduced to 64 bits.
func (i I64) Inc() I64 { return I64.cast(i + 1) }

// Dec returns i-1 reduced to 64 bits.
func (i I64) Dec() I64 { return I64.cast(i - 1) }

// Mul returns i*o reduced to 64 bits.
func (i I64) Mul[Int Integer](o Int) I64 { return I64.cast(i * I64(o)) }

// Div returns i divided by o.
func (i I64) Div(o I64) I64 { return I64.cast(i / o) }

// Mod returns i modulo o.
func (i I64) Mod(o I64) I64 { return I64.cast(i % o) }

// And returns i&o reduced to 64 bits.
func (i I64) And[Int Integer](o Int) I64 { return I64.cast(i & I64(o)) }

// Or returns i|o reduced to 64 bits.
func (i I64) Or[Int Integer](o Int) I64 { return I64.cast(i | I64(o)) }

// Xor returns i^o reduced to 64 bits.
func (i I64) Xor[Int Integer](o Int) I64 { return I64.cast(i ^ I64(o)) }

// Shr returns i>>o reduced to 64 bits.
func (i I64) Shr[Int Integer](o Int) I64 { return I64.cast(i >> o) }

// Shl returns i<<o reduced to 64 bits.
func (i I64) Shl[Int Integer](o Int) I64 { return I64.cast(i << o) }

// Not returns bitwise complement of i reduced to 64 bits.
func (i I64) Not() I64 { return I64.cast(^i) }

// String returns the canonical decimal representation of i.
func (i I64) String() string { return strconv.FormatInt(int64(i.cast()), 10) }

// Format implements fmt.Formatter using the canonical value as int64,
// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.
func (i I64) Format(f fmt.State, c rune) {
	fmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))
}

// Unsigned returns i as an unsigned U64 bit pattern.
func (i I64) Unsigned() U64 { return U64.cast(U64(i)) }

// Clamp returns value saturated into the representable range of I64.
func (i I64) Clamp[Int Integer](value Int) I64 {
	if value < 0 {
		return I64(max(int64(value), -9223372036854775808))
	}
	return I64(min(uint64(value), 0x7fffffffffffffff))
}

// Clip masks i to a bits-wide low field and sign-extends to 64 bits.
func (i I64) Clip(bits int) I64 {
	b := uint64(1) << (bits - 1)
	m := b*2 - 1
	return (I64(uint64(i)&m^b) - I64(b))
}

// Bit returns bit index as 0 or 1; negative indices count from the MSB.
func (i I64) Bit(index int) I64 {
	if index < 0 {
		index = 64 + index
	}
	return (i >> I64(index)) & 1
}

// SetBit sets bit index to v&1 in place; negative indices count from the MSB.
func (i *I64) SetBit[Int Integer](index int, v Int) {
	if index < 0 {
		index = 64 + index
	}
	bit := I64(1) << I64(index)
	*i = I64.cast((*i &^ bit) | ((I64(v) & 1) << I64(index)))
}

// Bits returns the inclusive bit field from lo through hi,
// negative indices count from the MSB, and if lo>hi the range is swapped.
func (i I64) Bits(lo, hi int) I64 {
	p := 64
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I64((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	return (i & mask) >> I64(lo)
}

// SetBits sets bits lo through hi to v in place; index rules match Bits.
func (i *I64) SetBits[Int Integer](lo, hi int, v Int) {
	p := 64
	if lo < 0 {
		lo = p + lo
	}
	if hi < 0 {
		hi = p + hi
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	mask := I64((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)
	*i = I64.cast((*i &^ mask) | ((I64(v) << I64(lo)) & mask))
}

// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.
// A negative lo counts from the MSB.
func (i I64) Get[F sized[W], W any](lo int) F {
	if lo < 0 {
		lo = 64 + lo
	}
	var f F
	var w W
	unused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)
	return F(i>>lo) << unused >> unused
}

// At returns a Range over bit lo, or over bits lo through hi, to modify them in
// place; index rules match Bits. It panics if given more than 2 indices.
func (i *I64) At(lo int, hi ...int) Range[I64] {
	if len(hi) > 1 {
		panic("bit: At takes 1 or 2 indices")
	}
	if lo < 0 {
		lo = 64 + lo
	}
	last := lo
	if len(hi) > 0 {
		last = hi[0]
		if last < 0 {
			last = 64 + last
		}
	}
	return Range[I64]{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: 0}
}

// Byte returns the byte at index idx.
func (i I64) Byte(idx int) U8 { return U8(i.Bits(idx*8, idx*8+7)) }

// SetByte sets the byte at index idx to v.
func (i *I64) SetByte[Int Integer](idx int, v Int) {
	lo := idx * 8
	if lo < 0 {
		lo = 64 + lo
	}
	mask := I64(uint64(0xff) << lo)
	*i = I64.cast((*i &^ mask) | ((I64(v) << uint(lo)) & mask))
}
