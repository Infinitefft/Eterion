package generativeui

import "encoding/json"

// Node 只保存公共信息；组件属性由各自的具体类型表达。
// Properties 是 Go 内部结构，JSON 编解码仍使用 MVP 的扁平字段。
type Node struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Label      string         `json:"label"`
	Properties NodeProperties `json:"-"`
}

// 组件属性的具体类型限定在本包，保证 JSON 判别与属性类型一致。
type NodeProperties interface {
	nodeType() string
}

type FlatNode struct {
	Node
	ParentID *string `json:"parentId"`
}

type Block struct {
	ID           string         `json:"id"`
	InitialState map[string]any `json:"initialState"`
}

type Value struct {
	Fn   string   `json:"fn"`
	Args []string `json:"args"`
}

type MathExpression struct {
	Type     string          `json:"type"`
	Value    *float64        `json:"value,omitempty"`
	Key      string          `json:"key,omitempty"`
	Operator string          `json:"operator,omitempty"`
	Left     *MathExpression `json:"left,omitempty"`
	Right    *MathExpression `json:"right,omitempty"`
}

type CardProperties struct {
}

func (*CardProperties) nodeType() string { return "card" }

type CheckboxProperties struct {
	Bind string `json:"bind,omitempty"`
}

func (*CheckboxProperties) nodeType() string { return "checkbox" }

type ProgressProperties struct {
	Max       *float64        `json:"max,omitempty"`
	ValueFrom json.RawMessage `json:"valueFrom,omitempty"`
}

func (*ProgressProperties) nodeType() string { return "progress" }

type SliderProperties struct {
	Bind string   `json:"bind,omitempty"`
	Min  *float64 `json:"min,omitempty"`
	Max  *float64 `json:"max,omitempty"`
	Step *float64 `json:"step,omitempty"`
}

func (*SliderProperties) nodeType() string { return "slider" }

type NumberProperties struct {
	ValueFrom json.RawMessage `json:"valueFrom,omitempty"`
}

func (*NumberProperties) nodeType() string { return "number" }

type InputProperties struct {
	Bind      string `json:"bind,omitempty"`
	Required  bool   `json:"required,omitempty"`
	MinLength *int   `json:"minLength,omitempty"`
	MaxLength *int   `json:"maxLength,omitempty"`
}

func (*InputProperties) nodeType() string { return "input" }

type SelectProperties struct {
	Bind     string         `json:"bind,omitempty"`
	Required bool           `json:"required,omitempty"`
	Options  []SelectOption `json:"options,omitempty"`
}

type SelectOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func (*SelectProperties) nodeType() string { return "select" }

type ButtonProperties struct {
	Keys           []string `json:"keys,omitempty"`
	PromptTemplate string   `json:"promptTemplate,omitempty"`
}

func (*ButtonProperties) nodeType() string { return "button" }

type ImageProperties struct {
	URL string `json:"url,omitempty"`
	Alt string `json:"alt,omitempty"`
}

func (*ImageProperties) nodeType() string { return "image" }

type ImageGalleryProperties struct {
	Images []ImageItem `json:"images,omitempty"`
}

type ImageItem struct {
	URL   string `json:"url"`
	Label string `json:"label"`
	Alt   string `json:"alt"`
}

func (*ImageGalleryProperties) nodeType() string { return "imageGallery" }

const (
	PartTypeText = "text"
	PartTypeUI   = "ui"
)

// Part 表示一条消息中有序排列的正文或 UI 块。
// Type 是片段判别字段，与组件节点自己的 Type 处于不同层级。
type Part struct {
	Type  string
	Text  string
	ID    string
	Block *UIBlock
}

// UIBlock 在流式块头基础上保存展示树；初始状态不承载用户后续交互值。
type UIBlock struct {
	Block
	Tree *UINode `json:"tree"`
}

// UINode 是保存和展示使用的递归树；传输节点的 parentId 不进入树。
type UINode struct {
	Node
	Children []UINode
}

// ContentEvent 是内容层事件，尚未附加 WS 的消息身份或序号。
type ContentEvent struct {
	Type    string    `json:"type"`
	Text    string    `json:"text,omitempty"`
	Block   *Block    `json:"block,omitempty"`
	BlockID string    `json:"blockId,omitempty"`
	Node    *FlatNode `json:"node,omitempty"`
	Message string    `json:"message,omitempty"`
	Code    string    `json:"code,omitempty"`
}
