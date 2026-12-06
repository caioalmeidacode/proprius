//go:build !windows

package fan

import "errors"

func available() bool { return false }

func openCards() ([]card, func(), error) {
	return nil, nil, errors.New("controle de ventoinha só existe no Windows")
}
