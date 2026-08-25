package rack

type PowerBroker interface {
	Plan(branches []string, mainFirst bool) []string
	Execute(ops []string) error
}

func PowerOff(broker PowerBroker, r Rack, branchIDs []string) ([]string, error) {
	// 下电顺序：先断开全部支路，最后断总闸。
	// 先断总闸会导致支路尚未断开即整体失电（存储阵列异常掉电）。
	ops := broker.Plan(branchIDs, false)
	if err := broker.Execute(ops); err != nil {
		return nil, err
	}
	return ops, nil
}

func PowerRestore(broker PowerBroker) error {
	return broker.Execute([]string{"open-main", "open-branch:all"})
}
