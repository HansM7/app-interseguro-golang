package services

import "math"

// QRResult contiene las matrices Q y R resultantes
type QRResult struct {
	Q [][]float64 `json:"Q"`
	R [][]float64 `json:"R"`
}

// FactorizarQR descompone la matriz A en Q y R usando Gram-Schmidt
func FactorizarQR(A [][]float64) QRResult {
	filas := len(A)
	cols := len(A[0])

	// Q y R inicializados en cero
	Q := matrizCero(filas, cols)
	R := matrizCero(cols, cols)

	for j := 0; j < cols; j++ {
		// Columna j de A
		v := columna(A, j)

		// Restar proyecciones de columnas anteriores de Q
		for i := 0; i < j; i++ {
			qi := columna(Q, i)
			R[i][j] = productoInterno(qi, v)
			v = restar(v, escalar(qi, R[i][j]))
		}

		// Norma del vector resultante
		R[j][j] = norma(v)

		// Columna j de Q = v normalizado
		for i := 0; i < filas; i++ {
			if R[j][j] != 0 {
				Q[i][j] = v[i] / R[j][j]
			}
		}
	}

	return QRResult{Q: Q, R: R}
}

// --- Helpers matemáticos ---

func matrizCero(filas, cols int) [][]float64 {
	m := make([][]float64, filas)
	for i := range m {
		m[i] = make([]float64, cols)
	}
	return m
}

func columna(m [][]float64, j int) []float64 {
	col := make([]float64, len(m))
	for i := range m {
		col[i] = m[i][j]
	}
	return col
}

func productoInterno(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func norma(v []float64) float64 {
	return math.Sqrt(productoInterno(v, v))
}

func restar(a, b []float64) []float64 {
	r := make([]float64, len(a))
	for i := range a {
		r[i] = a[i] - b[i]
	}
	return r
}

func escalar(v []float64, s float64) []float64 {
	r := make([]float64, len(v))
	for i := range v {
		r[i] = v[i] * s
	}
	return r
}