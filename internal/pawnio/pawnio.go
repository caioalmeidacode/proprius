package pawnio

import (
	_ "embed"
	"errors"
)

//go:embed modules/AMDFamily17.bin
var AMDFamily17 []byte

var (
	ErrMissing = errors.New("o PawnIO não está instalado")
	ErrRestart = errors.New("o PawnIO está instalado, mas só carrega depois de reiniciar o computador")
)

const functionNameBytes = 32

func request(function string, in []uint64) []byte {
	b := make([]byte, functionNameBytes+8*len(in))
	copy(b[:functionNameBytes-1], function)
	for i, v := range in {
		for k := 0; k < 8; k++ {
			b[functionNameBytes+8*i+k] = byte(v >> (8 * k))
		}
	}
	return b
}
