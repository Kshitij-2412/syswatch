//go:build !linux && !darwin

package collector

func ReadSnapshot() (Snapshot, error) {
	return Snapshot{}, ErrUnsupportedOS
}
