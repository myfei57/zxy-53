package store

import (
	"os"
	"time"
)

func (s *Store) WriteFile(name string, data []byte) error {
	target := s.Path(name)
	tmp := target + ".tmp-" + time.Now().Format("150405.000000000")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func (s *Store) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(s.Path(name))
}
