package types

type CardProperties struct {
}

func (*CardProperties) nodeType() string { return "card" }

func (properties *CardProperties) validate(state map[string]any, label string) error {
	// 这里只检查当前节点的属性。
	// children 或 parentId 的层级规则由对应入口负责。
	return nil
}
