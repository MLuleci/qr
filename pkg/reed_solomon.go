package qr

/**
* Implementation of Galois Field arithmetic for GF(2^8).
* See: https://en.wikiversity.org/wiki/Reed%E2%80%93Solomon_codes_for_coders
 */

var gf_exp = [512]uint8{}
var gf_log = [256]uint8{}

const prime = 0x11d // x^8 + x^4 + x^3 + x + 1

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gf_exp[i] = uint8(x)
		gf_log[x] = uint8(i)
		
		x <<= 1 // multiply by alpha (2) using fast shift
		if x >= 256 {
			// reduce modulo using the irreducible polynomial so that
			// x remains within GF(2^8) and is coprime to other elements
			x ^= prime
		}
	}

	// Over-allocate gf_exp to avoid modulus operations
	for i := 255; i < 512; i++ {
		gf_exp[i] = gf_exp[i-255]
	}
}

func gfMul(lhs uint8, rhs uint8) uint8 {
	if lhs == 0 || rhs == 0 {
		return 0
	}
	logSum := int(gf_log[lhs]) + int(gf_log[rhs])
	return gf_exp[logSum] // no modulus needed due to over-allocation
}

func gfPow(x uint8, power int) uint8 {
	return gf_exp[(int(gf_log[x])*power)%255]
}

// Multiplies two polynomials p and q over GF(2^8).
// The polynomials are represented as slices of uint8 coefficients,
// where the lowest index corresponds to the highest degree term.
func gfPolyMul(p []uint8, q []uint8) []uint8 {
	result := make([]uint8, len(p)+len(q)-1)

	// Multiply the two polynomials like a vector outer product
	for j, Q := range q {
		for i, P := range p {
			result[i+j] ^= gfMul(P, Q)
		}
	}

	return result
}

// Creates a generator polynomial of specified degree over GF(2^8).
// See: https://en.wikipedia.org/wiki/Reed%E2%80%93Solomon_error_correction#The_BCH_view:_The_codeword_as_a_sequence_of_coefficients
func makeGenerator(degree int) []uint8 {
	result := []uint8{1}
	for i := 0; i < degree; i++ {
		result = gfPolyMul(result, []uint8{1, gfPow(2, i)})
	}
	return result
}

// Perform synthetic division (aka Horner's method) on GF(2^8) polynomials.
// Returns the quotient and remainder.
func gfPolyDiv(dividend []uint8, divisor []uint8) ([]uint8, []uint8) {
	// Copy the dividend:
	result := make([]uint8, len(dividend))
	copy(result, dividend)

	for i := 0; i <= len(dividend)-len(divisor); i++ {
		coef := result[i]
		if coef == 0 {
			continue // log(0) is undefined
		}

		for j := 1; j < len(divisor); j++ {
			if divisor[j] != 0 {
				// Multiply divisor's coefficient by leading term coefficient
				// and subtract from the current position in result
				result[i+j] ^= gfMul(divisor[j], coef)
			}
		}
	}

	// The result now contains the quotient and remainder,
	// where the length of the remainder is len(divisor)-1
	index := len(dividend) - len(divisor) + 1
	return result[:index], result[index:]
}

func rsRemainder(data []byte, degree int) []byte {
	if len(data)+degree > 255 {
		panic("data length + degree exceeds 255")
	}

	generator := makeGenerator(degree)

	// Initialize message polynomial with data and space for error correction
	message := make([]byte, len(data)+degree)
	copy(message, data)

	// Perform polynomial division to find the remainder
	_, remainder := gfPolyDiv(message, generator)
	return remainder
}