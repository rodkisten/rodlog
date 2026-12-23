//go:build !linux

package clipboard

import "io"

func discardPendingInput(input io.Reader) error {
	return nil
}
