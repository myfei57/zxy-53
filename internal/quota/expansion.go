package quota

import "errors"

func ExpandCapacity(s *Store, roomID string, addKW float64) (Baseline, error) {
	current, ok := s.Get(roomID)
	if !ok {
		return Baseline{}, errors.New("baseline not found")
	}
	return s.Refresh(roomID, current.InstalledKW+addKW)
}
