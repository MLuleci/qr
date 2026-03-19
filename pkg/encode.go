package qr

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	EclLow = iota
	EclMedium
	EclQuartile
	EclHigh
)

const (
	ModeNumeric 		 = 0b0001
	ModeAlphanumeric = 0b0010
	ModeByte         = 0b0100
)

const ALPHANUMERIC_CHARSET = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"

// Number of error correction codewords per block for a given version and error correction level.
// These come from the QR code specification, and are designed so that no more than 15 errors can be corrected per block.
var ECC_CODEWORDS_PER_BLOCK = [4][41]int{
	// Version: (0 is included for padding, and has an illegal value)
	//0, 1, 2, 3, 4, 5, 6, 7, 8, 9,10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40    Error correction level
	{-1,  7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},  // Low
	{-1, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28},  // Medium
	{-1, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},  // Quartile
	{-1, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},  // High
}

// Number of blocks (with error correction codewords) for a given version and error correction level. These also come from the QR code specification.
var NUM_ERROR_CORRECTION_BLOCKS = [4][41]int{
	// Version: (0 is included for padding, and has an illegal value)
	//0, 1, 2, 3, 4, 5, 6, 7, 8, 9,10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40    Error correction level
	{-1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4,  4,  4,  4,  4,  6,  6,  6,  6,  7,  8,  8,  9,  9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},  // Low
	{-1, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5,  5,  8,  9,  9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},  // Medium
	{-1, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8,  8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},  // Quartile
	{-1, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81},  // High
}

type Segment struct {
	mode int
	len int // number of characters (digits, letters, or bytes), not bits
	data []bool
}

func isNumeric(data string) bool {
	for _, r := range data {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isAlphanumeric(data string) bool {
	for _, r := range data {
		if !strings.ContainsRune(ALPHANUMERIC_CHARSET, r) {
			return false
		}
	}
	return true
}

func appendBits(arr *[]bool, value int, numBits int) {
	// Appends the `numBits` LSBs of `value` to `arr`, in reverse order
	for i := numBits - 1; i >= 0; i-- {
		*arr = append(*arr, (value >> i) & 1 != 0)
	}
}

func NewNumericSegment(digits string) (Segment, error) {
	if !isNumeric(digits) {
		return Segment{}, fmt.Errorf("input contains non-numeric characters")
	}

	count := len(digits)
	data := make([]bool, count * 3 + int(math.Ceil(float64(count) / 3.0)))

	for c := range slices.Chunk([]rune(digits), 3) {
		// There's 3 1/3 bits per digit, which turns out to be:
		// - 10 bits for 3 digits (eg. 999 = 0b1111100111), and
		// - 7 bits for 2 digits (eg. 99 = 0b1100011), and
		// - 4 bits for 1 digit (eg. 9 = 0b1001).
		n := 0
		for _, d := range c {
			n = n * 10 + int(d - '0')
		}

		// Encode the number into bits, starting from the least significant bit.
		// Again, there's 3 bits per digit, +1 for the remainder
		appendBits(&data, n, len(c) * 3 + 1)
	}

	return Segment {
		mode: ModeNumeric,
		len: count,
		data: data,
	}, nil
}

func NewAlphanumericSegment(text string) (Segment, error) {
	if !isAlphanumeric(text) {
		return Segment{}, fmt.Errorf("input contains non-alphanumeric characters")
	}

	count := len(text)
	data := make([]bool, count * 5 + int(math.Ceil(float64(count) / 2.0)))

	for c := range slices.Chunk([]rune(text), 2) {
		// There's 5 1/2 bits per character, which are encoded according to the alphanumeric character set.
		// Two characters are encoded as 11 bits like `45 * char1 + chart2`, and
		// a single character is encoded as 6 bits as just `char1`
		n := 0
		for _, d := range c {
			i := strings.IndexRune(ALPHANUMERIC_CHARSET, d)
			if i == -1 {
				panic("invalid character in alphanumeric segment: " + string(d))
			}
			n = n * 45 + i
		}

		// 11 bits for 2 characters, or 6 bits for 1 character
		appendBits(&data, n, len(c) * 5 + 1)
	}

	return Segment {
		mode: ModeAlphanumeric,
		len: count,
		data: data,
	}, nil
}

func NewByteSegment(bytes []byte) Segment {
	count := len(bytes)
	data := make([]bool, 0, count * 8)

	// Simplest encoding, just 8 bits per byte, starting from the least significant bit.
	for _, b := range bytes {
		appendBits(&data, int(b), 8)
	}

	return Segment {
		mode: ModeByte,
		len: count,
		data: data,
	}
}

func (s Segment) toBits(version int) []bool {
	lengthBits := getLengthBits(version, s.mode)
	bits := make([]bool, 0, 4 + lengthBits + len(s.data))

	appendBits(&bits, ModeByte, 4)
	appendBits(&bits, s.len, lengthBits)
	
	bits = append(bits, s.data...)
	return bits
}

// Number of total bits available for a given version and error correction level.
// Calculated by subtracting all function patterns and format information from the total number of modules/bits.
// See: https://en.wikipedia.org/wiki/QR_code#/media/File:QRCode-2-Structure.png
func getTotalCapacity(version int) int {
	modules := 17 + 4 * version
	
	contentBits := (modules * modules)
	contentBits -= 45 // separators (1x8 = 45 modules)
	contentBits -= 147 // finder patterns (3x7x7 = 147 modules)
	
	if version >= 2 {
		numAlignments := []int{1, 6, 13, 22, 33, 46}[version / 7]
		contentBits -= numAlignments * 25 // alignment patterns (25 * K modules)
	}

	contentBits -= 2 * (modules - 16) // timing patterns (2 * (N - 16) modules)
	contentBits -= 31 // format info (31 modules)

	if version >= 7 {
		contentBits -= 36 // version info (36 modules for versions >= 7)
	}

	return contentBits
}

// Number of data bits available for a given version and error correction level.
// Calculated by subtracting the number of error correction codewords from the total capacity.
func getDataCapacity(version int, ecl int) int {
	return getTotalCapacity(version) - ECC_CODEWORDS_PER_BLOCK[ecl][version] * NUM_ERROR_CORRECTION_BLOCKS[ecl][version] * 8
}

func getBitsRequired(segments []Segment, version int) int {
	result := 0
	for _, s := range segments {
		lengthBits := getLengthBits(version, s.mode)
		maxLength := 1 << lengthBits
		if s.len >= maxLength {
			return -1 // segment is too long for the given version and mode
		}
		result += 4 + lengthBits + len(s.data) // 4 bits for mode, then length bits, then data bits
	}
	return result
}

func getLengthBits(version int, mode int) int {
	index := (version + 7) / 17 // magic formula
	switch mode {
	case ModeNumeric:
		return []int{10, 12, 14}[index]
	case ModeAlphanumeric:
		return []int{9, 11, 13}[index]
	case ModeByte:
		return []int{8, 16, 16}[index]
	default:
		panic("invalid mode: " + string(mode))
	}
}

func computeErrorCorrection(data []byte, version int, ecl int) []byte {
	numBlocks := NUM_ERROR_CORRECTION_BLOCKS[ecl][version] // Number of blocks (w/ ECC)
	eccPerBlock := ECC_CODEWORDS_PER_BLOCK[ecl][version] // Number of error correction codewords per block
	totalCapacity := getTotalCapacity(version) / 8 // Total number of codewords available for data + ECC
	numShortBlocks := numBlocks - (totalCapacity % numBlocks) // Number of blocks that have less data (to account for uneven division)
	shortBlockLength := totalCapacity / numBlocks // Number of data codewords in the short blocks (ignores remainder)

	blocks := make([][]byte, 0, numBlocks)
	offset := 0
	for i := 0; i < numBlocks; i++ {
		blockLength := shortBlockLength - eccPerBlock
		if i >= numShortBlocks {
			blockLength++ // Longer blocks have 1 more data codeword
		}

		dataSlice := data[offset:offset+blockLength]
		offset += blockLength
		ecc := rsRemainder(dataSlice, eccPerBlock)
		if i < numShortBlocks {
			// Short blocks are padded to match the length of long blocks
			// so that the interleaving step is simpler. This padding byte is skipped.
			dataSlice = append(dataSlice, 0)
		}
		dataSlice = append(dataSlice, ecc...)
		blocks = append(blocks, dataSlice)
	}

	// Interleave the blocks together
	result := make([]byte, 0, totalCapacity)
	for i := 0; i < shortBlockLength + 1; i++ {
		for j, block := range blocks {
			// Skip the padding byte in short blocks (and use it in long blocks)
			if j >= numShortBlocks || i != shortBlockLength - eccPerBlock {
				result = append(result, block[i])
			}
		}
	}

	return result
}

type Encoded struct {
	Version int
	Ecl int
	Data []byte
}

func EncodeSegments(segments []Segment, ecl int) (Encoded, error) {
	// 1. Pick the required version based on the amount of data to be stored at the given error correction level
	bitsUsed := 0
	version := 1
	for ; version <= 40; version++ {
		capacity := getDataCapacity(version, ecl)
		required := getBitsRequired(segments, version)

		if required != -1 && required <= capacity {
			bitsUsed = required
			break
		} else if version == 40 {
			return Encoded{}, fmt.Errorf("data is too long to be encoded in a QR code")
		}
	}

	// 2. Check if we can use a higher error correction level for the same version, and if so, upgrade to it
	for newEcl := ecl + 1; newEcl <= EclHigh; newEcl++ {
		capacity := getDataCapacity(version, newEcl)
		if bitsUsed <= capacity {
			ecl = newEcl
		}
	}

	// 3. Prepare the bit stream of segments
	stream := make([]bool, 0, bitsUsed)
	for _, segment := range segments {
		stream = append(stream, segment.toBits(version)...)
	}

	// 4. Pad the bit stream if needed
	// Add least 4 bits for the terminator, but can be less if out of capacity
	capacity := getDataCapacity(version, ecl)
	numZeros := min(capacity - len(stream), 4)
	appendBits(&stream, 0, numZeros)

	// Pad the stream with zeros to be byte-aligned
	numZeros = (8 - (len(stream) % 8)) % 8
	appendBits(&stream, 0, numZeros)

	// Pack the stream with alternating bytes until we reach capacity
	// These bytes (0xEC and 0x11) come from the QR code specification.
	padByte := 0xEC // 0xEC ^ 0xFD = 0x11, and vice versa
	for len(stream) < capacity {
		appendBits(&stream, padByte, 8)
		padByte ^= 0xFD
	}

	// 5. Pack bit stream into bytes
	bytes := make([]byte, len(stream)/8)
	for i, bit := range stream {
		if bit {
			// i >> 3 = i / 8
			// 7 - (i & 7) = 7 - (i % 8)
			bytes[i >> 3] |= 1 << (7 - (i & 7))
		}
	}

	// 6. Apply Reed-Solomon encoding
	return Encoded{
		Version: version,
		Ecl:     ecl,
		Data:    computeErrorCorrection(bytes, version, ecl),
	}, nil
}