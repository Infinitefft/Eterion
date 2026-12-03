package chat

import (
	"context"
	"encoding/json"

	"github.com/Infinitefft/Eterion/services/api/internal/generativeui"
)

func (m *RunManager) appendContent(ctx context.Context, run *Run, output *Message, stream *generativeui.ContentStream, delta string) error {
	events, parseErr := stream.Push(delta)
	parts, err := stream.PartsJSON()
	if err != nil {
		return err
	}
	// 解析失败也保留本批已接受的内容；事务失败则不能发布或更新已提交消息。
	if err := m.persistContent(ctx, run, output, delta, parts, events); err != nil {
		return err
	}
	return parseErr
}

func (m *RunManager) finishContent(ctx context.Context, run *Run, output *Message, stream *generativeui.ContentStream, fullText string) (json.RawMessage, error) {
	if fullText != output.Content {
		// 保留既有的最终正文权威语义；完成消息替换内容，不重放已发布节点。
		rebuilt := generativeui.NewContentStream()
		if _, err := rebuilt.Push(fullText); err != nil {
			return nil, err
		}
		if _, err := rebuilt.Finish(); err != nil {
			return nil, err
		}
		return rebuilt.PartsJSON()
	}
	events, parseErr := stream.Finish()
	parts, err := stream.PartsJSON()
	if err != nil {
		return nil, err
	}
	if len(events) > 0 {
		if err := m.persistContent(ctx, run, output, "", parts, events); err != nil {
			return nil, err
		}
	}
	return parts, parseErr
}

func (m *RunManager) persistContent(ctx context.Context, run *Run, output *Message, delta string, parts json.RawMessage, events []generativeui.ContentEvent) error {
	now := m.now()
	firstSeq, err := m.repository.AppendContent(ctx, run.ID, run.OutputMessageID, delta, parts, len(events), now)
	if err != nil {
		return err
	}
	output.Content += delta
	output.Parts, output.UpdatedAt = parts, now
	for index, event := range events {
		m.publisher.MessageContent(*run, firstSeq+int64(index), event)
	}
	return nil
}
