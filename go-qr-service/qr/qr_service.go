package qr

import (
	"errors"
	"math"
)

func QRDecomposition(A Matrix) (Matrix, Matrix, error) {
	m := len(A)
	if m == 0 {
		return nil, nil, errors.New("matrix cannot be empty")
	}
	n := len(A[0])
	for i := range A {
		if len(A[i]) != n {
			return nil, nil, errors.New("matrix must be rectangular")
		}
	}

	Q := make(Matrix, m)
	for i := range Q {
		Q[i] = make([]float64, n)
	}
	R := make(Matrix, n)
	for i := range R {
		R[i] = make([]float64, n)
	}

	for j := 0; j < n; j++ {
		v := getColumn(A, j)

		for i := 0; i < j; i++ {
			qi := getColumn(Q, i)
			R[i][j] = dot(qi, getColumn(A, j))
			v = sub(v, scale(getColumn(Q, i), R[i][j]))
		}

		R[j][j] = norm(v)
		if R[j][j] == 0 {
			return nil, nil, errors.New("Error de columnas")
		}

		qj := scale(v, 1.0/R[j][j])
		setColumn(Q, j, qj)
	}

	return Q, R, nil
}

func getColumn(A Matrix, col int) []float64 {
	m := len(A)
	c := make([]float64, m)
	for i := 0; i < m; i++ {
		c[i] = A[i][col]
	}
	return c
}

func setColumn(A Matrix, col int, v []float64) {
	for i := 0; i < len(A); i++ {
		A[i][col] = v[i]
	}
}

func dot(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func norm(v []float64) float64 {
	return math.Sqrt(dot(v, v))
}

func sub(a, b []float64) []float64 {
	res := make([]float64, len(a))
	for i := range a {
		res[i] = a[i] - b[i]
	}
	return res
}

func scale(v []float64, s float64) []float64 {
	res := make([]float64, len(v))
	for i := range v {
		res[i] = v[i] * s
	}
	return res
}
