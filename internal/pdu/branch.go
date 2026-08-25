package pdu

import (
	"errors"
	"strings"
)

type Branch struct {
	ID     string
	Label  string
	Closed bool
}

func (p *PDU) Branches() []Branch {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Branch, len(p.branches))
	copy(out, p.branches)
	return out
}

func (p *PDU) BranchState(id string) (Branch, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, branch := range p.branches {
		if branch.ID == id {
			return branch, true
		}
	}
	return Branch{}, false
}

func (p *PDU) Execute(ops []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, op := range ops {
		switch {
		case op == "close-main":
			if !p.main {
				return errors.New("main breaker already closed")
			}
			p.main = false
		case op == "open-main":
			p.main = true
		case strings.HasPrefix(op, "close-branch:"):
			if err := p.closeBranchLocked(strings.TrimPrefix(op, "close-branch:")); err != nil {
				return err
			}
		case strings.HasPrefix(op, "open-branch:"):
			if err := p.openBranchLocked(strings.TrimPrefix(op, "open-branch:")); err != nil {
				return err
			}
		default:
			return errors.New("unknown power operation: " + op)
		}
		p.ops = append(p.ops, op)
	}
	return nil
}

func (p *PDU) closeBranchLocked(id string) error {
	if id == "all" {
		for i := range p.branches {
			if p.branches[i].Closed {
				return errors.New("branch already closed: " + p.branches[i].ID)
			}
			p.branches[i].Closed = true
		}
		return nil
	}
	for i := range p.branches {
		if p.branches[i].ID == id {
			if p.branches[i].Closed {
				return errors.New("branch already closed: " + id)
			}
			p.branches[i].Closed = true
			return nil
		}
	}
	return errors.New("branch not found: " + id)
}

func (p *PDU) openBranchLocked(id string) error {
	if id == "all" {
		for i := range p.branches {
			p.branches[i].Closed = false
		}
		return nil
	}
	for i := range p.branches {
		if p.branches[i].ID == id {
			p.branches[i].Closed = false
			return nil
		}
	}
	return errors.New("branch not found: " + id)
}
