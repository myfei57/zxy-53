package pdu

func BuildPowerOffOrder(branches []string, mainFirst bool) []string {
	var ops []string
	if mainFirst {
		ops = append(ops, "close-main")
		ops = append(ops, branchOps(branches)...)
		return ops
	}
	ops = append(ops, branchOps(branches)...)
	ops = append(ops, "close-main")
	return ops
}

func branchOps(branches []string) []string {
	ops := make([]string, 0, len(branches))
	for _, id := range branches {
		ops = append(ops, "close-branch:"+id)
	}
	return ops
}

func (p *PDU) Plan(branches []string, mainFirst bool) []string {
	return BuildPowerOffOrder(branches, mainFirst)
}
