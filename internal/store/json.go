package store

import (
	"bufio"
	"encoding/json"
	"io"
)

func (s *Store) WriteJSON(name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return s.WriteFile(name, data)
}

func (s *Store) ReadJSON(name string, value any) error {
	data, err := s.ReadFile(name)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, value)
}

func newLineScanner(reader io.Reader) *bufio.Scanner {
	return bufio.NewScanner(reader)
}
