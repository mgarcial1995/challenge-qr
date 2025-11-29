package qr

type Matrix [][]float64

type QRRequest struct {
	Matrix Matrix `json:"matrix"`
}

type QRResponse struct {
	Q Matrix `json:"q"`
	R Matrix `json:"r"`
}

type StatsResponse struct {
	MaxValue       float64            `json:"maxValue"`
	MinValue       float64            `json:"minValue"`
	TotalSum       float64            `json:"totalSum"`
	Average        float64            `json:"average"`
	DiagonalMatrix map[string]bool    `json:"diagonalMatrix"`
}

type FullResponse struct {
	QR    QRResponse    `json:"qr"`
	Stats StatsResponse `json:"stats"`
}
