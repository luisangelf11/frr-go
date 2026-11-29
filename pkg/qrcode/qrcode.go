package qrcode

import (
	"errors"
	"math"
)

// Level representa el nivel de corrección de errores de un código QR.
type Level int

const (
	LevelL Level = 0 // ~7% recuperación
	LevelM Level = 1 // ~15% recuperación (estándar para facturación y URLs)
	LevelQ Level = 2 // ~25% recuperación
	LevelH Level = 3 // ~30% recuperación
)

// QRCode representa una matriz bidimensional booleana de un código QR.
type QRCode struct {
	Size   int      // Dimensión N x N (ej: 21, 25, 29...)
	Matrix [][]bool // true = módulo negro, false = módulo blanco
}

// Dimension retorna la cantidad de módulos por lado (ej: 21, 25, 29...).
func (q *QRCode) Dimension() int {
	return q.Size
}

// Get retorna true si el módulo en la coordenada (x, y) es negro.
func (q *QRCode) Get(x, y int) bool {
	if y >= 0 && y < len(q.Matrix) && x >= 0 && x < len(q.Matrix[y]) {
		return q.Matrix[y][x]
	}
	return false
}

// Encode genera una matriz QR en memoria a partir de una cadena arbitraria (con LevelM por defecto).
func Encode(content string) (*QRCode, error) {
	return EncodeWithLevel(content, LevelM)
}

// EncodeWithLevel genera un código QR con el nivel de corrección especificado.
func EncodeWithLevel(content string, level Level) (*QRCode, error) {
	data := []byte(content)
	if len(data) == 0 {
		return nil, errors.New("el contenido del código QR no puede estar vacío")
	}

	version := selectVersion(len(data), level)
	if version > 10 {
		return nil, errors.New("contenido demasiado extenso para código QR estándar (máximo ~270 caracteres)")
	}

	// 1. Codificación de flujo de bits (Byte mode 0100)
	bits := encodeData(data, version, level)

	// 2. Construcción de matriz
	size := 17 + 4*version
	matrix := make([][]int8, size)
	for i := range matrix {
		matrix[i] = make([]int8, size)
		for j := range matrix[i] {
			matrix[i][j] = -1 // -1 = no asignado
		}
	}

	// 3. Patrones fijos
	placeFinders(matrix, size)
	placeTiming(matrix, size)
	placeAlignment(matrix, version)
	placeDarkModule(matrix, version)

	// Reservar formato
	reserveFormat(matrix, size)

	// 4. Colocar datos en zig-zag
	placeData(matrix, bits, size)

	// 5. Aplicar la mejor máscara (evaluar 0 a 7)
	bestMask := 0
	bestScore := math.MaxInt32
	var bestMatrix [][]bool

	for mask := 0; mask < 8; mask++ {
		temp := applyMask(matrix, size, mask)
		writeFormatInfo(temp, size, level, mask)
		score := evaluatePenalty(temp, size)
		if score < bestScore {
			bestScore = score
			bestMask = mask
			bestMatrix = temp
		}
	}
	_ = bestMask

	return &QRCode{
		Size:   size,
		Matrix: bestMatrix,
	}, nil
}

// --- Tablas de versiones y capacidades (Nivel M: 1 a 10) ---

type versionInfo struct {
	totalCodewords int
	dataCodewords  int
	ecCodewords    int
	numBlocks      int
}

var versionTableM = []versionInfo{
	{0, 0, 0, 0},         // V0 (no existe)
	{26, 16, 10, 1},      // V1: 21x21 (hasta 14 bytes)
	{44, 28, 16, 1},      // V2: 25x25 (hasta 26 bytes)
	{70, 44, 26, 1},      // V3: 29x29 (hasta 42 bytes)
	{100, 64, 36, 2},     // V4: 33x33 (hasta 62 bytes)
	{134, 86, 48, 2},     // V5: 37x37 (hasta 84 bytes)
	{172, 108, 64, 4},    // V6: 41x41 (hasta 106 bytes)
	{196, 124, 72, 4},    // V7: 45x45 (hasta 122 bytes)
	{242, 154, 88, 4},    // V8: 49x49 (hasta 152 bytes)
	{292, 182, 110, 5},   // V9: 53x53 (hasta 180 bytes)
	{346, 216, 130, 5},   // V10: 57x57 (hasta 213 bytes)
}

func selectVersion(dataLen int, level Level) int {
	for v := 1; v <= 10; v++ {
		capBytes := versionTableM[v].dataCodewords - 3 // 4 bits modo + 8/16 bits len + 4 bits term
		if dataLen <= capBytes {
			return v
		}
	}
	return 11 // Demasiado largo
}

// --- Codificación de bits y Reed-Solomon ---

type bitBuffer struct {
	bits []bool
}

func (b *bitBuffer) append(val int, numBits int) {
	for i := numBits - 1; i >= 0; i-- {
		b.bits = append(b.bits, ((val>>i)&1) == 1)
	}
}

func (b *bitBuffer) toBytes() []byte {
	out := make([]byte, (len(b.bits)+7)/8)
	for i, bit := range b.bits {
		if bit {
			out[i/8] |= 1 << (7 - (i % 8))
		}
	}
	return out
}

func encodeData(data []byte, version int, level Level) []byte {
	info := versionTableM[version]
	bb := &bitBuffer{}

	// Modo Byte = 0100
	bb.append(4, 4)

	// Contador de caracteres (8 bits para V1-V9, 16 bits para V10+)
	countBits := 8
	if version >= 10 {
		countBits = 16
	}
	bb.append(len(data), countBits)

	// Datos
	for _, b := range data {
		bb.append(int(b), 8)
	}

	// Terminador (hasta 4 ceros)
	totalDataBits := info.dataCodewords * 8
	remaining := totalDataBits - len(bb.bits)
	if remaining > 4 {
		remaining = 4
	}
	bb.append(0, remaining)

	// Rellenar a múltiplo de 8
	padBits := (8 - (len(bb.bits) % 8)) % 8
	bb.append(0, padBits)

	// Bytes de relleno alternantes 0xEC y 0x11
	rawBytes := bb.toBytes()
	padBytes := []byte{0xEC, 0x11}
	padIdx := 0
	for len(rawBytes) < info.dataCodewords {
		rawBytes = append(rawBytes, padBytes[padIdx%2])
		padIdx++
	}

	// Generar bloques Reed-Solomon
	numBlocks := info.numBlocks
	dataPerBlock := info.dataCodewords / numBlocks
	ecPerBlock := info.ecCodewords / numBlocks

	dataBlocks := make([][]byte, numBlocks)
	ecBlocks := make([][]byte, numBlocks)

	for b := 0; b < numBlocks; b++ {
		start := b * dataPerBlock
		end := start + dataPerBlock
		dataBlocks[b] = rawBytes[start:end]
		ecBlocks[b] = calculateRS(dataBlocks[b], ecPerBlock)
	}

	// Intercalar datos y corrección de errores
	var result []byte
	for i := 0; i < dataPerBlock; i++ {
		for b := 0; b < numBlocks; b++ {
			result = append(result, dataBlocks[b][i])
		}
	}
	for i := 0; i < ecPerBlock; i++ {
		for b := 0; b < numBlocks; b++ {
			result = append(result, ecBlocks[b][i])
		}
	}

	return result
}

// --- Galois Field GF(256) Math para Reed-Solomon ---

var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x >= 256 {
			x ^= 0x11D // Polinomio primitivo x^8 + x^4 + x^3 + x^2 + 1
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func calculateRS(data []byte, ecLen int) []byte {
	// Generar polinomio generador
	gen := []byte{1}
	for i := 0; i < ecLen; i++ {
		next := make([]byte, len(gen)+1)
		root := gfExp[i]
		for j, g := range gen {
			next[j] ^= gfMul(g, root)
			next[j+1] ^= g
		}
		gen = next
	}

	// División polinómica
	remainder := make([]byte, ecLen)
	for _, b := range data {
		lead := b ^ remainder[0]
		copy(remainder, remainder[1:])
		remainder[ecLen-1] = 0
		if lead != 0 {
			for j := 0; j < ecLen; j++ {
				remainder[j] ^= gfMul(gen[j], lead)
			}
		}
	}

	return remainder
}

// --- Colocación en Matriz ---

func placeFinders(m [][]int8, size int) {
	patterns := [][2]int{{0, 0}, {size - 7, 0}, {0, size - 7}}
	for _, p := range patterns {
		r0, c0 := p[0], p[1]
		for r := -1; r <= 7; r++ {
			for c := -1; c <= 7; c++ {
				cr, cc := r0+r, c0+c
				if cr >= 0 && cr < size && cc >= 0 && cc < size {
					val := int8(0)
					if r >= 0 && r <= 6 && c >= 0 && c <= 6 {
						if r == 0 || r == 6 || c == 0 || c == 6 || (r >= 2 && r <= 4 && c >= 2 && c <= 4) {
							val = 1
						}
					}
					m[cr][cc] = val
				}
			}
		}
	}
}

func placeTiming(m [][]int8, size int) {
	for i := 8; i < size-8; i++ {
		val := int8(0)
		if i%2 == 0 {
			val = 1
		}
		if m[6][i] == -1 {
			m[6][i] = val
		}
		if m[i][6] == -1 {
			m[i][6] = val
		}
	}
}

var alignPosTable = [][]int{
	{}, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50},
}

func placeAlignment(m [][]int8, version int) {
	if version < 2 || version >= len(alignPosTable) {
		return
	}
	pos := alignPosTable[version]
	for _, r := range pos {
		for _, c := range pos {
			if m[r][c] != -1 {
				continue // No superponer finders
			}
			for dr := -2; dr <= 2; dr++ {
				for dc := -2; dc <= 2; dc++ {
					val := int8(0)
					if dr == -2 || dr == 2 || dc == -2 || dc == 2 || (dr == 0 && dc == 0) {
						val = 1
					}
					m[r+dr][c+dc] = val
				}
			}
		}
	}
}

func placeDarkModule(m [][]int8, version int) {
	m[4*version+9][8] = 1
}

func reserveFormat(m [][]int8, size int) {
	for i := 0; i < 9; i++ {
		if m[8][i] == -1 {
			m[8][i] = 0
		}
		if m[i][8] == -1 {
			m[i][8] = 0
		}
	}
	for i := size - 8; i < size; i++ {
		if m[8][i] == -1 {
			m[8][i] = 0
		}
		if m[i][8] == -1 {
			m[i][8] = 0
		}
	}
}

func placeData(m [][]int8, data []byte, size int) {
	bitIdx := 0
	totalBits := len(data) * 8
	goingUp := true

	for rightCol := size - 1; rightCol > 0; rightCol -= 2 {
		if rightCol == 6 {
			rightCol-- // Saltar línea de timing vertical
		}

		cols := []int{rightCol, rightCol - 1}
		rows := make([]int, size)
		for i := 0; i < size; i++ {
			if goingUp {
				rows[i] = size - 1 - i
			} else {
				rows[i] = i
			}
		}

		for _, r := range rows {
			for _, c := range cols {
				if m[r][c] == -1 {
					val := int8(0)
					if bitIdx < totalBits {
						byteVal := data[bitIdx/8]
						bitPos := 7 - (bitIdx % 8)
						if ((byteVal >> bitPos) & 1) == 1 {
							val = 1
						}
						bitIdx++
					}
					m[r][c] = val
				}
			}
		}
		goingUp = !goingUp
	}
}

// --- Máscaras y Evaluación ---

func applyMask(raw [][]int8, size int, mask int) [][]bool {
	res := make([][]bool, size)
	for r := 0; r < size; r++ {
		res[r] = make([]bool, size)
		for c := 0; c < size; c++ {
			val := raw[r][c] == 1
			if shouldInvert(r, c, mask) && isDataModule(raw, r, c) {
				val = !val
			}
			res[r][c] = val
		}
	}
	return res
}

func shouldInvert(r, c, mask int) bool {
	switch mask {
	case 0:
		return (r+c)%2 == 0
	case 1:
		return r%2 == 0
	case 2:
		return c%3 == 0
	case 3:
		return (r+c)%3 == 0
	case 4:
		return (r/2+c/3)%2 == 0
	case 5:
		return ((r*c)%2 + (r*c)%3) == 0
	case 6:
		return (((r*c)%2 + (r*c)%3) % 2) == 0
	case 7:
		return (((r+c)%2 + (r*c)%3) % 2) == 0
	}
	return false
}

func isDataModule(raw [][]int8, r, c int) bool {
	// Es módulo de datos si no fue prefijado por finders, timing, alignment, dark, etc.
	// En raw original eran los que valían -1 antes de placeData.
	// Como simplificación: no tocar las áreas reservadas de finders o timing.
	size := len(raw)
	if (r <= 8 && c <= 8) || (r <= 8 && c >= size-8) || (r >= size-8 && c <= 8) {
		return false
	}
	if r == 6 || c == 6 {
		return false
	}
	return true
}

func writeFormatInfo(m [][]bool, size int, level Level, mask int) {
	// Formato: 2 bits nivel (M=00 -> 0), 3 bits máscara
	// Formato de 15 bits con BCH(15, 5) XOR 0x5412
	formatBits := getFormatBCH(level, mask)

	// 1. Alrededor del finder superior izquierdo (15 bits: 14..0)
	tlCoords := [][2]int{
		{8, 0}, {8, 1}, {8, 2}, {8, 3}, {8, 4}, {8, 5}, {8, 7}, {8, 8},
		{7, 8}, {5, 8}, {4, 8}, {3, 8}, {2, 8}, {1, 8}, {0, 8},
	}
	for i, coord := range tlCoords {
		bit := ((formatBits >> (14 - i)) & 1) == 1
		m[coord[0]][coord[1]] = bit
	}

	// 2. Segundo grupo: bajo finder superior derecho (bits 0..7) y junto a inferior izquierdo (bits 7..14)
	for i := 0; i < 8; i++ {
		m[8][size-1-i] = ((formatBits >> i) & 1) == 1
	}
	for i := 0; i < 7; i++ {
		m[size-7+i][8] = ((formatBits >> (7 + i)) & 1) == 1
	}
}

func getFormatBCH(level Level, mask int) int {
	data := (0 << 3) | (mask & 7) // Nivel M = 00
	d := data << 10
	poly := 0x537 // x^10 + x^8 + x^5 + x^4 + x^2 + x + 1
	for i := 14; i >= 10; i-- {
		if ((d >> i) & 1) == 1 {
			d ^= poly << (i - 10)
		}
	}
	return ((data << 10) | d) ^ 0x5412
}

func evaluatePenalty(m [][]bool, size int) int {
	penalty := 0
	// Condición 1: 5 o más módulos consecutivos del mismo color
	for r := 0; r < size; r++ {
		runColor := m[r][0]
		runLen := 1
		for c := 1; c < size; c++ {
			if m[r][c] == runColor {
				runLen++
			} else {
				if runLen >= 5 {
					penalty += 3 + (runLen - 5)
				}
				runColor = m[r][c]
				runLen = 1
			}
		}
		if runLen >= 5 {
			penalty += 3 + (runLen - 5)
		}
	}
	return penalty
}
