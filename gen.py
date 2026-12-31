#!/usr/bin/env python3
"""Generate types.go: u1..u64 and i1..i64 fixed-width integer types."""

import sys
from subprocess import call


def backing_unsigned(n: int) -> str:
    if n <= 8:
        return "uint8"
    if n <= 16:
        return "uint16"
    if n <= 32:
        return "uint32"
    return "uint64"


def backing_signed(n: int) -> str:
    if n <= 8:
        return "int8"
    if n <= 16:
        return "int16"
    if n <= 32:
        return "int32"
    return "int64"


def hex_mask(n: int) -> str:
    if n == 64:
        return "0xffffffffffffffff"
    return hex((1 << n) - 1)


def unused_bits(n: int) -> int:
    """Number of bits of the storage type that are not used by an n-bit integer."""
    return int(backing_unsigned(n).removeprefix("uint")) - n


def sign_extend(n: int) -> str:
    """Expression reducing i to n bits, sign-extended.

    Two shifts rather than a mask, a xor and a subtraction: it is faster, and
    cheap enough for the compiler to inline the methods using it.
    """
    unused = unused_bits(n)
    if unused == 0:
        return "i"
    return f"i << {unused} >> {unused}"


def write_unsigned(n: int) -> str:
    back = backing_unsigned(n)
    nm = f"U{n}"
    sig = f"I{n}"
    mask = hex_mask(n)
    lines = []
    a = lines.append

    a(f"")
    a(f"// {nm} is an {n}-bit unsigned integer.")
    a(f"type {nm} {back}")
    a(f"")
    a(f"// As{nm} returns a {nm} representing v reduced to {n} bits.")
    a(f"func As{nm}[Int Integer](v Int) {nm} {{ return {nm}.cast({nm}(v)) }}")
    a(f"")
    a(f"func ({nm}) nbits() int           {{ return {n} }}")
    a(f"func ({nm}) width() (w [{n}]uint8) {{ return }}")
    a(f"func (u {nm}) mask() {nm}         {{ return {mask} }}")
    a(f"func (u {nm}) cast() {nm}         {{ return u & u.mask() }}")
    a(f"")
    a(f"// Set assigns v reduced to {n} bits to u.")
    a(
        f"func (u *{nm}) Set[Int Integer](v Int) {nm} {{ *u = {nm}(v).cast(); return *u }}"
    )
    a(f"// Add returns u+o reduced to {n} bits.")
    a(f"func (u {nm}) Add[Int Integer](o Int) {nm} {{ return {nm}.cast(u + {nm}(o)) }}")
    a(f"// Sub returns u-o reduced to {n} bits.")
    a(f"func (u {nm}) Sub[Int Integer](o Int) {nm} {{ return {nm}.cast(u - {nm}(o)) }}")
    a(f"// Inc returns u+1 reduced to {n} bits.")
    a(f"func (u {nm}) Inc() {nm}          {{ return {nm}.cast(u + 1) }}")
    a(f"// Dec returns u-1 reduced to {n} bits.")
    a(f"func (u {nm}) Dec() {nm}          {{ return {nm}.cast(u - 1) }}")
    a(f"// Mul returns u*o reduced to {n} bits.")
    a(f"func (u {nm}) Mul[Int Integer](o Int) {nm} {{ return {nm}.cast(u * {nm}(o)) }}")
    a(f"// Div returns u divided by o.")
    a(f"func (u {nm}) Div(o {nm}) {nm}    {{ return {nm}.cast(u / o) }}")
    a(f"// Mod returns u modulo o.")
    a(f"func (u {nm}) Mod(o {nm}) {nm}    {{ return {nm}.cast(u % o) }}")
    a(f"// And returns u&o reduced to {n} bits.")
    a(f"func (u {nm}) And[Int Integer](o Int) {nm} {{ return {nm}.cast(u & {nm}(o)) }}")
    a(f"// Or returns u|o reduced to {n} bits.")
    a(f"func (u {nm}) Or[Int Integer](o Int) {nm} {{ return {nm}.cast(u | {nm}(o)) }}")
    a(f"// Xor returns u^o reduced to {n} bits.")
    a(f"func (u {nm}) Xor[Int Integer](o Int) {nm} {{ return {nm}.cast(u ^ {nm}(o)) }}")
    a(f"// Shr returns u>>o reduced to {n} bits.")
    a(f"func (u {nm}) Shr[Int Integer](o Int) {nm} {{ return {nm}.cast(u >> o) }}")
    a(f"// Shl returns u<<o reduced to {n} bits.")
    a(f"func (u {nm}) Shl[Int Integer](o Int) {nm} {{ return {nm}.cast(u << o) }}")
    a(f"// Not returns bitwise complement of u reduced to {n} bits.")
    a(f"func (u {nm}) Not() {nm}          {{ return {nm}.cast(^u) }}")
    a(f"")
    a(f"// String returns the canonical decimal representation of u.")
    a(
        f"func (u {nm}) String() string {{ return strconv.FormatUint(uint64(u.cast()), 10) }}"
    )
    a(f"")
    a(
        f"// Format implements fmt.Formatter using the canonical value as uint64, so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in unsigned formatting."
    )
    a(f"func (u {nm}) Format(f fmt.State, c rune) {{")
    a(f"\tfmt.Fprintf(f, fmt.FormatString(f, c), uint64(u.cast()))")
    a(f"}}")
    a(f"")
    a(f"// Signed returns u interpreted as a signed {nm} value.")
    a(f"func (u {nm}) Signed() {sig}     {{ return {sig}.cast({sig}(u)) }}")
    a(f"// Clamp returns value saturated into the representable range of {nm}.")
    a(f"func (u {nm}) Clamp[Int Integer](value Int) {nm} {{")
    a(f"\treturn {nm}(min(uint64(max(value, 0)), {mask}))")
    a(f"}}")
    a(f"// Clip masks u to a bits-wide low field.")
    a(f"func (u {nm}) Clip(bits int) {nm} {{")
    a(f"\tm := {nm}(1 << bits) - 1")
    a(f"\treturn u & m")
    a(f"}}")
    a(f"")
    a(f"// Bit returns bit index as 0 or 1; negative indices count from the MSB.")
    a(f"func (u {nm}) Bit(index int) {nm} {{")
    a(f"\tif index < 0 {{ index = {n} + index }}")
    a(f"\treturn (u >> {nm}(index)) & 1")
    a(f"}}")
    a(f"")
    a(f"// SetBit sets bit index to v&1 in place; negative indices count from the MSB.")
    a(f"func (u *{nm}) SetBit[Int Integer](index int, v Int) {{")
    a(f"\tif index < 0 {{ index = {n} + index }}")
    a(f"\tbit := {nm}(1) << {nm}(index)")
    a(f"\t*u = {nm}.cast((*u &^ bit) | (({nm}(v) & 1) << {nm}(index)))")
    a(f"}}")
    a(f"")
    a(f"// Bits returns the inclusive bit field from lo through hi,")
    a(f"// negative indices count from the MSB, and if lo>hi the range is swapped.")
    a(f"func (u {nm}) Bits(lo, hi int) {nm} {{")
    a(f"\tp := {n}")
    a(f"\tif lo < 0 {{ lo = p + lo }}")
    a(f"\tif hi < 0 {{ hi = p + hi }}")
    a(f"\tif lo > hi {{ lo, hi = hi, lo }}")
    a(f"\tmask := {nm}((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)")
    a(f"\treturn (u & mask) >> {nm}(lo)")
    a(f"}}")
    a(f"")
    a(f"// SetBits sets bits lo through hi to v in place; index rules match Bits.")
    a(f"func (u *{nm}) SetBits[Int Integer](lo, hi int, v Int) {{")
    a(f"\tp := {n}")
    a(f"\tif lo < 0 {{ lo = p + lo }}")
    a(f"\tif hi < 0 {{ hi = p + hi }}")
    a(f"\tif lo > hi {{ lo, hi = hi, lo }}")
    a(f"\tmask := {nm}((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)")
    a(f"\t*u = {nm}.cast((*u &^ mask) | (({nm}(v) << {nm}(lo)) & mask))")
    a(f"}}")
    a(f"")
    a(f"// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.")
    a(f"// A negative lo counts from the MSB.")
    a(f"func (u {nm}) Get[F sized[W], W any](lo int) F {{")
    a(f"\tif lo < 0 {{ lo = {n} + lo }}")
    a(f"\tvar f F")
    a(f"\tvar w W")
    a(f"\tunused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)")
    a(f"\treturn F(u>>lo) << unused >> unused")
    a(f"}}")
    a(f"")
    # Keep it small: functions returning u.At(lo, hi), to name a field, are inlined too.
    a(f"// At returns a Range over bit lo, or over bits lo through hi, to modify them in")
    a(f"// place; index rules match Bits. It panics if given more than 2 indices.")
    a(f"func (u *{nm}) At(lo int, hi ...int) Range[{nm}] {{")
    a(f"\tif len(hi) > 1 {{ panic(\"bit: At takes 1 or 2 indices\") }}")
    a(f"\tif lo < 0 {{ lo = {n} + lo }}")
    a(f"\tlast := lo")
    a(f"\tif len(hi) > 0 {{")
    a(f"\t\tlast = hi[0]")
    a(f"\t\tif last < 0 {{ last = {n} + last }}")
    a(f"\t}}")
    a(f"\treturn Range[{nm}]{{target: u, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: {unused_bits(n)}}}")
    a(f"}}")
    a(f"")
    a(f"// Byte returns the byte at index idx.")
    a(f"func (u {nm}) Byte(index int) U8 {{ return U8(u.Bits(index*8, index*8+7)) }}")
    a(f"")
    a(f"// SetByte sets byte index (0 = least significant) to v.")
    # Not written with SetBits, which would be too large to be inlined.
    a(f"func (u *{nm}) SetByte[Int Integer](index int, v Int) {{")
    a(f"\tlo := index * 8")
    a(f"\tif lo < 0 {{ lo = {n} + lo }}")
    a(f"\tmask := {nm}(uint64(0xff) << lo)")
    a(f"\t*u = {nm}.cast((*u &^ mask) | (({nm}(v) << uint(lo)) & mask))")
    a(f"}}")
    a(f"")

    return "\n".join(lines)


def write_signed(n: int) -> str:
    back = backing_signed(n)
    nm = f"I{n}"
    uns = f"U{n}"
    lines = []
    a = lines.append

    a(f"")
    a(f"// {nm} is an {n}-bit signed integer in two's complement.")
    a(f"type {nm} {back}")
    a(f"")
    a(f"// As{nm} returns a {nm} representing v reduced to {n} bits.")
    a(f"func As{nm}[Int Integer](v Int) {nm} {{ return {nm}.cast({nm}(v)) }}")
    a(f"")
    a(f"func ({nm}) nbits() int        {{ return {n} }}")
    a(f"func ({nm}) width() (w [{n}]uint8) {{ return }}")
    a(f"func (i {nm}) cast() {nm}      {{ return {sign_extend(n)} }}")
    a(f"")
    a(f"// Set assigns v reduced to {n} bits to u.")
    a(
        f"func (i *{nm}) Set[Int Integer](v Int) {nm} {{ *i = {nm}(v).cast(); return *i }}"
    )
    a(f"// Add returns i+o reduced to {n} bits.")
    a(f"func (i {nm}) Add[Int Integer](o Int) {nm} {{ return {nm}.cast(i + {nm}(o)) }}")
    a(f"// Sub returns i-o reduced to {n} bits.")
    a(f"func (i {nm}) Sub[Int Integer](o Int) {nm} {{ return {nm}.cast(i - {nm}(o)) }}")
    a(f"// Inc returns i+1 reduced to {n} bits.")
    a(f"func (i {nm}) Inc() {nm}       {{ return {nm}.cast(i + 1) }}")
    a(f"// Dec returns i-1 reduced to {n} bits.")
    a(f"func (i {nm}) Dec() {nm}       {{ return {nm}.cast(i - 1) }}")
    a(f"// Mul returns i*o reduced to {n} bits.")
    a(f"func (i {nm}) Mul[Int Integer](o Int) {nm} {{ return {nm}.cast(i * {nm}(o)) }}")
    a(f"// Div returns i divided by o.")
    a(f"func (i {nm}) Div(o {nm}) {nm} {{ return {nm}.cast(i / o) }}")
    a(f"// Mod returns i modulo o.")
    a(f"func (i {nm}) Mod(o {nm}) {nm} {{ return {nm}.cast(i % o) }}")
    a(f"// And returns i&o reduced to {n} bits.")
    a(f"func (i {nm}) And[Int Integer](o Int) {nm} {{ return {nm}.cast(i & {nm}(o)) }}")
    a(f"// Or returns i|o reduced to {n} bits.")
    a(f"func (i {nm}) Or[Int Integer](o Int) {nm} {{ return {nm}.cast(i | {nm}(o)) }}")
    a(f"// Xor returns i^o reduced to {n} bits.")
    a(f"func (i {nm}) Xor[Int Integer](o Int) {nm} {{ return {nm}.cast(i ^ {nm}(o)) }}")
    a(f"// Shr returns i>>o reduced to {n} bits.")
    a(f"func (i {nm}) Shr[Int Integer](o Int) {nm} {{ return {nm}.cast(i >> o) }}")
    a(f"// Shl returns i<<o reduced to {n} bits.")
    a(f"func (i {nm}) Shl[Int Integer](o Int) {nm} {{ return {nm}.cast(i << o) }}")
    a(f"// Not returns bitwise complement of i reduced to {n} bits.")
    a(f"func (i {nm}) Not() {nm}       {{ return {nm}.cast(^i) }}")
    a(f"")
    a(f"// String returns the canonical decimal representation of i.")
    a(
        f"func (i {nm}) String() string {{ return strconv.FormatInt(int64(i.cast()), 10) }}"
    )
    a(f"")
    a(f"// Format implements fmt.Formatter using the canonical value as int64, ")
    a(f"// so %%b, %%o, %%d, %%x, %%X, and %%v match Go's built-in signed formatting.")
    a(f"func (i {nm}) Format(f fmt.State, c rune) {{")
    a(f"\tfmt.Fprintf(f, fmt.FormatString(f, c), int64(i.cast()))")
    a(f"}}")
    a(f"")
    a(f"// Unsigned returns i as an unsigned {uns} bit pattern.")
    a(f"func (i {nm}) Unsigned() {uns}    {{ return {uns}.cast({uns}(i)) }}")
    a(f"// Clamp returns value saturated into the representable range of {nm}.")
    a(f"func (i {nm}) Clamp[Int Integer](value Int) {nm} {{")
    a(f"\tif value < 0 {{ return {nm}(max(int64(value), {-(1 << (n - 1))})) }}")
    a(f"\treturn {nm}(min(uint64(value), {hex((1 << (n - 1)) - 1)}))")
    a(f"}}")
    a(f"// Clip masks i to a bits-wide low field and sign-extends to {n} bits.")
    a(f"func (i {nm}) Clip(bits int) {nm} {{")
    a(f"\tb := uint64(1) << (bits - 1)")
    a(f"\tm := b*2 - 1")
    a(f"\treturn ({nm}(uint64(i) & m ^ b) - {nm}(b))")
    a(f"}}")
    a(f"")
    a(f"// Bit returns bit index as 0 or 1; negative indices count from the MSB.")
    a(f"func (i {nm}) Bit(index int) {nm} {{")
    a(f"\tif index < 0 {{ index = {n} + index }}")
    a(f"\treturn (i >> {nm}(index)) & 1")
    a(f"}}")
    a(f"")
    a(f"// SetBit sets bit index to v&1 in place; negative indices count from the MSB.")
    a(f"func (i *{nm}) SetBit[Int Integer](index int, v Int) {{")
    a(f"\tif index < 0 {{ index = {n} + index }}")
    a(f"\tbit := {nm}(1) << {nm}(index)")
    a(f"\t*i = {nm}.cast((*i &^ bit) | (({nm}(v) & 1) << {nm}(index)))")
    a(f"}}")
    a(f"")
    a(f"// Bits returns the inclusive bit field from lo through hi,")
    a(f"// negative indices count from the MSB, and if lo>hi the range is swapped.")
    a(f"func (i {nm}) Bits(lo, hi int) {nm} {{")
    a(f"\tp := {n}")
    a(f"\tif lo < 0 {{ lo = p + lo }}")
    a(f"\tif hi < 0 {{ hi = p + hi }}")
    a(f"\tif lo > hi {{ lo, hi = hi, lo }}")
    a(f"\tmask := {nm}((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)")
    a(f"\treturn (i & mask) >> {nm}(lo)")
    a(f"}}")
    a(f"")
    a(f"// SetBits sets bits lo through hi to v in place; index rules match Bits.")
    a(f"func (i *{nm}) SetBits[Int Integer](lo, hi int, v Int) {{")
    a(f"\tp := {n}")
    a(f"\tif lo < 0 {{ lo = p + lo }}")
    a(f"\tif hi < 0 {{ hi = p + hi }}")
    a(f"\tif lo > hi {{ lo, hi = hi, lo }}")
    a(f"\tmask := {nm}((uint64(0xffffffffffffffff) >> (64 - uint(hi-lo+1))) << lo)")
    a(f"\t*i = {nm}.cast((*i &^ mask) | (({nm}(v) << {nm}(lo)) & mask))")
    a(f"}}")
    a(f"")
    a(f"// Get returns the F stored at bit lo and above: x.Get[U6](2) is bits 2 through 7.")
    a(f"// A negative lo counts from the MSB.")
    a(f"func (i {nm}) Get[F sized[W], W any](lo int) F {{")
    a(f"\tif lo < 0 {{ lo = {n} + lo }}")
    a(f"\tvar f F")
    a(f"\tvar w W")
    a(f"\tunused := unsafe.Sizeof(f)*8 - unsafe.Sizeof(w)")
    a(f"\treturn F(i>>lo) << unused >> unused")
    a(f"}}")
    a(f"")
    # Keep it small: functions returning u.At(lo, hi), to name a field, are inlined too.
    a(f"// At returns a Range over bit lo, or over bits lo through hi, to modify them in")
    a(f"// place; index rules match Bits. It panics if given more than 2 indices.")
    a(f"func (i *{nm}) At(lo int, hi ...int) Range[{nm}] {{")
    a(f"\tif len(hi) > 1 {{ panic(\"bit: At takes 1 or 2 indices\") }}")
    a(f"\tif lo < 0 {{ lo = {n} + lo }}")
    a(f"\tlast := lo")
    a(f"\tif len(hi) > 0 {{")
    a(f"\t\tlast = hi[0]")
    a(f"\t\tif last < 0 {{ last = {n} + last }}")
    a(f"\t}}")
    a(f"\treturn Range[{nm}]{{target: i, mask: 2<<max(lo, last) - 1<<min(lo, last), shift: uint8(min(lo, last)), unused: {unused_bits(n)}}}")
    a(f"}}")
    a(f"")
    a(f"// Byte returns the byte at index idx.")
    a(f"func (i {nm}) Byte(idx int) U8 {{ return U8(i.Bits(idx*8, idx*8+7)) }}")
    a(f"")
    a(f"// SetByte sets the byte at index idx to v.")
    # Not written with SetBits, which would be too large to be inlined.
    a(f"func (i *{nm}) SetByte[Int Integer](idx int, v Int) {{")
    a(f"\tlo := idx * 8")
    a(f"\tif lo < 0 {{ lo = {n} + lo }}")
    a(f"\tmask := {nm}(uint64(0xff) << lo)")
    a(f"\t*i = {nm}.cast((*i &^ mask) | (({nm}(v) << uint(lo)) & mask))")
    a(f"}}")
    a(f"")

    return "\n".join(lines)


def main():
    out = [
        "// Generated Code; DO NOT EDIT.",
        "",
        "package bit",
        "",
        "import (",
        '\t"fmt"',
        '\t"strconv"',
        '\t"unsafe"',
        ")",
        "",
    ]
    for n in range(1, 65):
        out.append(write_unsigned(n))
        out.append(write_signed(n))
    text = "\n".join(out) + "\n"
    path = sys.argv[1] if len(sys.argv) > 1 else "types.go"
    with open(path, "w") as f:
        f.write(text)
    print(f"wrote {path} ({len(text):,} bytes, {text.count(chr(10))} lines)")
    call(["go", "fmt", "types.go"])


if __name__ == "__main__":
    main()
