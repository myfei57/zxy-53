package rack

type PowerBroker interface {
	Plan(branches []string, mainFirst bool) []string
	Execute(ops []string) error
}

func PowerOff(broker PowerBroker, r Rack, branchIDs []string) ([]string, error) {
	ops := broker.Plan(branchIDs, false)
	if err := broker.Execute(ops); err != nil {
		return nil, err
	}
	return ops, nil
}

func PowerRestore(broker PowerBroker) error {
	return broker.Execute([]string{"open-main", "open-branch:all"})
}
