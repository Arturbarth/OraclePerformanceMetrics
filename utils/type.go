package utils

import (
	"strconv"
)

// StringToFloat converte string para float64, retornando erro em caso de falha.
func StringToFloat(numero string) (float64, error) {
	i, err := strconv.ParseFloat(numero, 64)
	if err != nil {
		return 0, err
	}
	return i, nil
}

// FloatToString converte float64 para string com precisão definida.
func FloatToString(input_num float64, precision int) string {
	return strconv.FormatFloat(input_num, 'f', precision, 64)
}
