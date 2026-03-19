package qr

type Modules struct {
	Size int
	Contents [][]bool
}

type QRCode struct {
	Metadata Encoded
	Contents Modules
}

func EncodeText(text string, ecl int) (QRCode, error) {
	segment, err := NewAlphanumericSegment(text)
	if err != nil {
		return QRCode{}, err
	}

	encoded, err := EncodeSegments([]Segment{segment}, ecl)
	if err != nil {
		return QRCode{}, err
	}

	return QRCode{
		Metadata: encoded,
		Contents: makeModules(encoded.version, encoded.data, encoded.ecl),
	}, nil
}

func EncodeNumbers(numbers string, ecl int) (QRCode, error) {
	segment, err := NewNumericSegment(numbers)
	if err != nil {
		return QRCode{}, err
	}

	encoded, err := EncodeSegments([]Segment{segment}, ecl)
	if err != nil {
		return QRCode{}, err
	}

	return QRCode{
		Metadata: encoded,
		Contents: makeModules(encoded.version, encoded.data, encoded.ecl),
	}, nil
}

func EncodeBytes(bytes []byte, ecl int) (QRCode, error) {
	segment := NewByteSegment(bytes)

	encoded, err := EncodeSegments([]Segment{segment}, ecl)
	if err != nil {
		return QRCode{}, err
	}

	return QRCode{
		Metadata: encoded,
		Contents: makeModules(encoded.version, encoded.data, encoded.ecl),
	}, nil
}

func makeModules(version int, data []byte, ecl int) Modules {
	size := 17+4*version
	contents := make([][]bool, size)
	for i := range contents {
		contents[i] = make([]bool, size)
	}

	modules := Modules{
		Size: size,
		Contents: contents,
	}

	addFinderPatterns(&modules)
	addTimingPatterns(&modules)
	addAlignmentPatterns(&modules, version)

	return modules
}

func addFinderPatterns(modules *Modules) {
	// Top-left:
	addFinderPattern(modules, 0, 0)

	// Top-right:
	addFinderPattern(modules, modules.Size-7, 0)

	// Bottom-left:
	addFinderPattern(modules, 0, modules.Size-7)
}

func addFinderPattern(modules *Modules, x int, y int) {
	for i := x; i < x+7; i++ {
		for j := y; j < y+7; j++ {
			if i == x || i == x+6 || j == y || j == y+6 || (i >= x+2 && i <= x+4 && j >= y+2 && j <= y+4) {
				modules.Contents[j][i] = true
			}
		}
	}
}

func addTimingPatterns(modules *Modules) {
	// Horizontal:
	for x := 8; x < modules.Size-8; x++ {
		modules.Contents[6][x] = x%2 == 0
	}

	// Vertical:
	for y := 8; y < modules.Size-8; y++ {
		modules.Contents[y][6] = y%2 == 0
	}
}

func addAlignmentPatterns(modules *Modules, version int) {
	if version <= 1 {
		return
	}

	// TODO
}

func addAlignmentPattern(modules *Modules, x int, y int) {
	for i := x-2; i <= x+2; i++ {
		for j := y-2; j <= y+2; j++ {
			if i == x-2 || i == x+2 || j == y-2 || j == y+2 || (i == x && j == y) {
				modules.Contents[j][i] = true
			}
		}
	}
}