// Package bit provides fixed-width integers u1–u64 and i1–i64 with
// width-correct arithmetic, bit fields, byte access, clamping, and ranges.
package bit

// precision is implemented by every fixed-width type for internal use.
type precision interface {
	nbits() int
}

// sized is a fixed-width integer whose number of bits is the length of W, an
// array of bytes.
//
// Unlike a call to nbits, this makes the number of bits a constant in generic
// code, once compiled for a given type.
type sized[W any] interface {
	Integer
	width() W
}

// Un is an unsigned fixed-width integer.
type Un interface {
	Unsigned
	precision
}

// In is a signed fixed-width integer.
type In interface {
	Signed
	precision
}

// Integer is either Signed or Unsigned.
type Integer interface{ Signed | Unsigned }

// Unsigned is the set of unsigned storage types.
type Unsigned interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~uint
}

// Signed is the set of signed storage types.
type Signed interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

// Range is a read/write view of a contiguous bit field inside an integer.
type Range[T interface {
	Integer
	precision
}] struct {
	target *T
	mask   T
	shift  uint8
	unused uint8 // number of bits of the storage type that T doesn't use
}

// store assigns x, reduced to the number of bits of T, to the target.
func (r Range[T]) store(x T) { *r.target = x << r.unused >> r.unused }

// Val returns the field value, right-aligned (same as Bit for multi-bit fields).
func (r Range[T]) Val() T {
	return (*r.target & r.mask) >> T(r.shift)
}

// Bit returns the field value (same as Val).
func (r Range[T]) Bit() T {
	return (*r.target & r.mask) >> T(r.shift)
}

// Assign copies the bit field from o into r's position and width.
func (r Range[T]) Assign[O interface {
	Integer
	precision
}](o *Range[O]) Range[T] {
	return r.Set(o.Val())
}

// Set writes value o into the field (masked and shifted).
func (r Range[T]) Set[Int Integer](o Int) Range[T] {
	r.store((*r.target &^ r.mask) | ((T(o) << r.shift) & r.mask))
	return r
}

// Inc increments the field by one within the field mask.
func (r Range[T]) Inc() Range[T] {
	r.store((*r.target &^ r.mask) | ((*r.target + (1 << r.shift)) & r.mask))
	return r
}

// Dec decrements the field by one within the field mask.
func (r Range[T]) Dec() Range[T] {
	r.store((*r.target &^ r.mask) | ((*r.target - (1 << r.shift)) & r.mask))
	return r
}

// Add adds o to the field value within the field mask.
func (r Range[T]) Add[Int Integer](o Int) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) + T(o)
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// Sub subtracts o from the field value within the field mask.
func (r Range[T]) Sub[Int Integer](o Int) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) - T(o)
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// Mul multiplies the field value by o within the field mask.
func (r Range[T]) Mul[Int Integer](o Int) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) * T(o)
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// Div divides the field value by o within the field mask.
func (r Range[T]) Div(o T) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) / o
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// Mod replaces the field with (field % o) within the field mask.
func (r Range[T]) Mod(o T) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) % o
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// Shl left-shifts the field value by o within the field mask.
func (r Range[T]) Shl[Int Integer](o Int) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) << o
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// Shr right-shifts the field value by o within the field mask.
func (r Range[T]) Shr[Int Integer](o Int) Range[T] {
	value := ((*r.target & r.mask) >> T(r.shift)) >> o
	r.store((*r.target &^ r.mask) | ((value << r.shift) & r.mask))
	return r
}

// And bitwise-ANDs the field with o (other bits unchanged outside the mask).
func (r Range[T]) And[Int Integer](o Int) Range[T] {
	r.store(*r.target & (^r.mask | ((T(o) << r.shift) & r.mask)))
	return r
}

// Xor bitwise-XORs the field with o.
func (r Range[T]) Xor[Int Integer](o Int) Range[T] {
	r.store(*r.target ^ ((T(o) << r.shift) & r.mask))
	return r
}

// Or bitwise-ORs the field with o.
func (r Range[T]) Or[Int Integer](o Int) Range[T] {
	r.store(*r.target | ((T(o) << r.shift) & r.mask))
	return r
}
