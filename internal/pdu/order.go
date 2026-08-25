package pdu

func BuildPowerOffOrder(branches []string, mainFirst bool) []string {
	ops := make([]string, 0, len(branches)+1)
	if mainFirst {
		ops = append(ops, "close-main")
	}
	// 支路全部断开后，再断总闸：避免下游支路仍带电时先切断总闸，
	// 造成存储阵列异常掉电。
	ops = append(ops, branchOps(branches)...)
	if !mainFirst {
		ops = append(ops, "close-main")
	}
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
