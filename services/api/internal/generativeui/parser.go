package generativeui

import (
	"fmt"
	"strings"
)

const (
	uiStartMarker = ":::ui"
	uiEndMarker = ":::endui"
	maxUIRecordBytes = 64 * 1024
)

type ParsedPart struct {
	Kind string
	Text string
}

type Parser struct {
	pending string
	inUI bool
	atLineStart bool
	emit func(ParsedPart) error
}

func (p *Parser) Push(chunk string) error {
	p.pending += chunk;

	for p.pending != "" {
		if p.inUI {
			boundary := strings.IndexByte(p.pending, '\n')

			if boundary == -1 {
				if len(p.pending) > maxUIRecordBytes {
					return fmt.Errorf("UI record exceeds size limit")
				}
				break
			}

			if boundary > maxUIRecordBytes {
				return fmt.Errorf("UI record exceeds size limit")
			}

			line := strings.TrimSuffix(p.pending[:boundary], "\r")
			p.pending = p.pending[boundary+1:]

			if line == uiEndMarker {
				p.inUI = false
				p.atLineStart = true

				if err := p.emit(ParsedPart{Kind: "ui.end"}); err != nil {
					return err
				}
			} else {
				if err := p.emit(ParsedPart{
					Kind: "ui.line",
					Text: line,
				}); err != nil {
					return err
				}
			}

			continue
		}

		if p.atLineStart {
			boundary := strings.IndexByte(p.pending, '\n')

			if boundary != -1 {
				line := strings.TrimSuffix(p.pending[:boundary], "\r")

				if line == uiStartMarker {
					p.pending = p.pending[boundary+1:]
					p.inUI = true
					
					if err := p.emit(ParsedPart{Kind: "ui.start"}); err != nil {
						return err
					}

					continue
				}
			} else if strings.HasPrefix(uiStartMarker+"\r", p.pending) {
				// 例如 ":"、":::u"、":::ui" 或 ":::ui\r"。
				// 它们仍可能组成完整标记，暂时不能当正文发出去。
				break
			}
		}

		boundary := strings.IndexByte(p.pending, '\n')
		var text string

		if boundary == -1 {
			text = p.pending
			p.pending = ""
			p.atLineStart = false
		} else {
			text = p.pending[:boundary+1]
			p.pending = p.pending[boundary+1:]
			p.atLineStart = true
		}

		if err := p.emit(ParsedPart{
			Kind: "text",
			Text: text,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (p *Parser) Finish() error {
	if p.inUI {
		if strings.TrimSuffix(p.pending, "\r") == uiEndMarker {
			p.pending = ""
			p.inUI = false;
			p.atLineStart = true
			
			return p.emit(ParsedPart{Kind: "ui.end"})
		}
		// 仍处于 UI 模式，却没有完整结束标记，说明块未闭合。
		// 必须在这里返回，避免下面将残留的 UI JSON 当正文发出。
		return fmt.Errorf("UI block is missing %s", uiEndMarker)
	}

	if p.pending != "" {
		text := p.pending
		p.pending = ""

		return p.emit(ParsedPart{
			Kind: "text",
			Text: text,
		})
	}

	return nil
}

func NewParser(emit func(ParsedPart) error) *Parser {
	return &Parser{
		atLineStart: true,
		emit:        emit,
	}
}