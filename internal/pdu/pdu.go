package pdu

import "sync"

type PDU struct {
	ID       string
	RoomID   string
	Name     string
	mu       sync.Mutex
	branches []Branch
	main     bool
	ops      []string
}

func NewPDU(id, roomID, name string, branchIDs []string) *PDU {
	p := &PDU{ID: id, RoomID: roomID, Name: name, main: true}
	for _, branchID := range branchIDs {
		p.branches = append(p.branches, Branch{ID: branchID, Label: branchID})
	}
	return p
}

func (p *PDU) IDAndRoom() (string, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ID, p.RoomID
}

func (p *PDU) Operations() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, len(p.ops))
	copy(out, p.ops)
	return out
}

func (p *PDU) MainClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.main
}
