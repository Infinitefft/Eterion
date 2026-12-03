package types

// UIBlock 在流式块头基础上保存展示树；初始状态不承载用户后续交互值。
type UIBlock struct {
	Block
	Tree *UINode `json:"tree"`
}
