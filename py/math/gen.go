package math

import "github.com/goplus/lib/py"

var pyMod = py.Module{Name: "math"}

// Return the arc cosine (measured in radians) of x.
//
// The result is between 0 and pi.
func Acos(x *py.Object) *py.Object {
	return pyMod.Call("acos", x)
}

// Return the inverse hyperbolic cosine of x.
func Acosh(x *py.Object) *py.Object {
	return pyMod.Call("acosh", x)
}

// Return the arc sine (measured in radians) of x.
//
// The result is between -pi/2 and pi/2.
func Asin(x *py.Object) *py.Object {
	return pyMod.Call("asin", x)
}

// Return the inverse hyperbolic sine of x.
func Asinh(x *py.Object) *py.Object {
	return pyMod.Call("asinh", x)
}

// Return the arc tangent (measured in radians) of x.
//
// The result is between -pi/2 and pi/2.
func Atan(x *py.Object) *py.Object {
	return pyMod.Call("atan", x)
}

// Return the arc tangent (measured in radians) of y/x.
//
// Unlike atan(y/x), the signs of both x and y are considered.
func Atan2(y *py.Object, x *py.Object) *py.Object {
	return pyMod.Call("atan2", y, x)
}

// Return the inverse hyperbolic tangent of x.
func Atanh(x *py.Object) *py.Object {
	return pyMod.Call("atanh", x)
}

// Return the cube root of x.
func Cbrt(x *py.Object) *py.Object {
	return pyMod.Call("cbrt", x)
}

// Return the ceiling of x as an Integral.
//
// This is the smallest integer >= x.
func Ceil(x *py.Object) *py.Object {
	return pyMod.Call("ceil", x)
}

// Return a float with the magnitude (absolute value) of x but the sign of y.
//
// On platforms that support signed zeros, copysign(1.0, -0.0)
// returns -1.0.
func Copysign(x *py.Object, y *py.Object) *py.Object {
	return pyMod.Call("copysign", x, y)
}

// Return the cosine of x (measured in radians).
func Cos(x *py.Object) *py.Object {
	return pyMod.Call("cos", x)
}

// Return the hyperbolic cosine of x.
func Cosh(x *py.Object) *py.Object {
	return pyMod.Call("cosh", x)
}

// Convert angle x from radians to degrees.
func Degrees(x *py.Object) *py.Object {
	return pyMod.Call("degrees", x)
}

// Return the Euclidean distance between two points p and q.
//
// The points should be specified as sequences (or iterables) of
// coordinates.  Both inputs must have the same dimension.
//
// Roughly equivalent to:
//
//	sqrt(sum((px - qx) ** 2.0 for px, qx in zip(p, q)))
func Dist(p *py.Object, q *py.Object) *py.Object {
	return pyMod.Call("dist", p, q)
}

// Error function at x.
func Erf(x *py.Object) *py.Object {
	return pyMod.Call("erf", x)
}

// Complementary error function at x.
func Erfc(x *py.Object) *py.Object {
	return pyMod.Call("erfc", x)
}

// Return e raised to the power of x.
func Exp(x *py.Object) *py.Object {
	return pyMod.Call("exp", x)
}

// Return 2 raised to the power of x.
func Exp2(x *py.Object) *py.Object {
	return pyMod.Call("exp2", x)
}

// Return exp(x)-1.
//
// This function avoids the loss of precision involved in the direct evaluation of exp(x)-1 for small x.
func Expm1(x *py.Object) *py.Object {
	return pyMod.Call("expm1", x)
}

// Return the absolute value of the float x.
func Fabs(x *py.Object) *py.Object {
	return pyMod.Call("fabs", x)
}

// Find n!.
//
// Raise a ValueError if x is negative or non-integral.
func Factorial(n *py.Object) *py.Object {
	return pyMod.Call("factorial", n)
}

// Return the floor of x as an Integral.
//
// This is the largest integer <= x.
func Floor(x *py.Object) *py.Object {
	return pyMod.Call("floor", x)
}

// Return fmod(x, y), according to platform C.
//
// x % y may differ.
func Fmod(x *py.Object, y *py.Object) *py.Object {
	return pyMod.Call("fmod", x, y)
}

// Return the mantissa and exponent of x, as pair (m, e).
//
// m is a float and e is an int, such that x = m * 2.**e.
// If x is 0, m and e are both 0.  Else 0.5 <= abs(m) < 1.0.
func Frexp(x *py.Object) *py.Object {
	return pyMod.Call("frexp", x)
}

// Return an accurate floating point sum of values in the iterable seq.
//
// Assumes IEEE-754 floating point arithmetic.
func Fsum(seq *py.Object) *py.Object {
	return pyMod.Call("fsum", seq)
}

// Gamma function at x.
func Gamma(x *py.Object) *py.Object {
	return pyMod.Call("gamma", x)
}

// Greatest Common Divisor.
func Gcd(args ...interface{}) *py.Object {
	return pyMod.CallAny("gcd", args...)
}

// Return True if x is neither an infinity nor a NaN, and False otherwise.
func Isfinite(x *py.Object) *py.Object {
	return pyMod.Call("isfinite", x)
}

// Return True if x is a positive or negative infinity, and False otherwise.
func Isinf(x *py.Object) *py.Object {
	return pyMod.Call("isinf", x)
}

// Return True if x is a NaN (not a number), and False otherwise.
func Isnan(x *py.Object) *py.Object {
	return pyMod.Call("isnan", x)
}

// Return the integer part of the square root of the input.
func Isqrt(n *py.Object) *py.Object {
	return pyMod.Call("isqrt", n)
}

// Least Common Multiple.
func Lcm(args ...interface{}) *py.Object {
	return pyMod.CallAny("lcm", args...)
}

// Return x * (2**i).
//
// This is essentially the inverse of frexp().
func Ldexp(x *py.Object, i *py.Object) *py.Object {
	return pyMod.Call("ldexp", x, i)
}

// Natural logarithm of absolute value of Gamma function at x.
func Lgamma(x *py.Object) *py.Object {
	return pyMod.Call("lgamma", x)
}

// Return the base 10 logarithm of x.
func Log10(x *py.Object) *py.Object {
	return pyMod.Call("log10", x)
}

// Return the base 2 logarithm of x.
func Log2(x *py.Object) *py.Object {
	return pyMod.Call("log2", x)
}

// Return the fractional and integer parts of x.
//
// Both results carry the sign of x and are floats.
func Modf(x *py.Object) *py.Object {
	return pyMod.Call("modf", x)
}

// Return x**y (x to the power of y).
func Pow(x *py.Object, y *py.Object) *py.Object {
	return pyMod.Call("pow", x, y)
}

// Convert angle x from degrees to radians.
func Radians(x *py.Object) *py.Object {
	return pyMod.Call("radians", x)
}

// Difference between x and the closest integer multiple of y.
//
// Return x - n*y where n*y is the closest integer multiple of y.
// In the case where x is exactly halfway between two multiples of
// y, the nearest even value of n is used. The result is always exact.
func Remainder(x *py.Object, y *py.Object) *py.Object {
	return pyMod.Call("remainder", x, y)
}

// Return the sine of x (measured in radians).
func Sin(x *py.Object) *py.Object {
	return pyMod.Call("sin", x)
}

// Return the hyperbolic sine of x.
func Sinh(x *py.Object) *py.Object {
	return pyMod.Call("sinh", x)
}

// Return the square root of x.
func Sqrt(x *py.Object) *py.Object {
	return pyMod.Call("sqrt", x)
}

// Return the tangent of x (measured in radians).
func Tan(x *py.Object) *py.Object {
	return pyMod.Call("tan", x)
}

// Return the hyperbolic tangent of x.
func Tanh(x *py.Object) *py.Object {
	return pyMod.Call("tanh", x)
}

// Return the sum of products of values from two iterables p and q.
//
// Roughly equivalent to:
//
//	sum(itertools.starmap(operator.mul, zip(p, q, strict=True)))
//
// For float and mixed int/float inputs, the intermediate products
// and sums are computed with extended precision.
func Sumprod(p *py.Object, q *py.Object) *py.Object {
	return pyMod.Call("sumprod", p, q)
}

// Truncates the Real x to the nearest Integral toward 0.
//
// Uses the __trunc__ magic method.
func Trunc(x *py.Object) *py.Object {
	return pyMod.Call("trunc", x)
}

// Calculate the product of all the elements in the input iterable.
//
// The default start value for the product is 1.
//
// When the iterable is empty, return the start value.  This function is
// intended specifically for use with numeric values and may reject
// non-numeric types.
func Prod(iterable *py.Object) *py.Object {
	return pyMod.Call("prod", iterable)
}

// Number of ways to choose k items from n items without repetition and with order.
//
// Evaluates to n! / (n - k)! when k <= n and evaluates
// to zero when k > n.
//
// If k is not specified or is None, then k defaults to n
// and the function returns n!.
//
// Raises TypeError if either of the arguments are not integers.
// Raises ValueError if either of the arguments are negative.
func Perm(n *py.Object, k *py.Object) *py.Object {
	return pyMod.Call("perm", n, k)
}

// Number of ways to choose k items from n items without repetition and without order.
//
// Evaluates to n! / (k! * (n - k)!) when k <= n and evaluates
// to zero when k > n.
//
// Also called the binomial coefficient because it is equivalent
// to the coefficient of k-th term in polynomial expansion of the
// expression (1 + x)**n.
//
// Raises TypeError if either of the arguments are not integers.
// Raises ValueError if either of the arguments are negative.
func Comb(n *py.Object, k *py.Object) *py.Object {
	return pyMod.Call("comb", n, k)
}

// Return the floating-point value the given number of steps after x towards y.
//
// If steps is not specified or is None, it defaults to 1.
//
// Raises a TypeError, if x or y is not a double, or if steps is not an integer.
// Raises ValueError if steps is negative.
func Nextafter(x *py.Object, y *py.Object) *py.Object {
	return pyMod.Call("nextafter", x, y)
}

// Return the value of the least significant bit of the float x.
func Ulp(x *py.Object) *py.Object {
	return pyMod.Call("ulp", x)
}
