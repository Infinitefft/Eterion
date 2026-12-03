package chat

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/Infinitefft/Eterion/services/api/internal/agent"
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

// 只合并相邻同类 delta；所有边界事件都先刷出文本，再沿用原来的事务和序号分配。
// 有界队列将 SSE 读取与写库解耦，不改变事件顺序，也不积累无限量的模型输出。
func consumeBatchedStream(ctx context.Context, produce func(context.Context, func(agent.Event) error) error, handle func(context.Context, agent.Event) error) error {
	streamCtx, cancel := context.WithCancel(ctx)
	events := make(chan agent.Event, 32)
	done := make(chan struct{})
	var producerErr error
	go func() {
		producerErr = produce(streamCtx, func(event agent.Event) error {
			select {
			case <-streamCtx.Done():
				return streamCtx.Err()
			case events <- event:
				return nil
			}
		})
		close(done)
		close(events)
	}()
	defer func() { cancel(); <-done }()

	var pending agent.Event
	var text strings.Builder
	var timer *time.Timer
	var tick <-chan time.Time
	stopTimer := func() {
		if timer != nil {
			timer.Stop()
		}
		tick = nil
	}
	defer stopTimer()
	flush := func(flushCtx context.Context) error {
		stopTimer()
		if text.Len() == 0 {
			return nil
		}
		pending.Delta = text.String()
		text.Reset()
		if flushCtx.Err() != nil {
			var cleanupCancel context.CancelFunc
			flushCtx, cleanupCancel = context.WithTimeout(context.WithoutCancel(flushCtx), 5*time.Second)
			defer cleanupCancel()
		}
		return handle(flushCtx, pending)
	}
	for {
		select {
		case <-ctx.Done():
			// 终态处理也使用独立清理上下文；保留已经消费但尚未落库的最后一批文本。
			err := flush(ctx)
			if err != nil {
				return err
			}
			return ctx.Err()
		case <-tick:
			if err := flush(ctx); err != nil {
				return err
			}
		case event, ok := <-events:
			if !ok {
				if err := flush(ctx); err != nil {
					return err
				}
				<-done
				return producerErr
			}
			isDelta := event.Type == agent.EventThinkingDelta || event.Type == agent.EventContentDelta
			if !isDelta || (text.Len() > 0 && (pending.Type != event.Type || pending.RunID != event.RunID)) {
				if err := flush(ctx); err != nil {
					return err
				}
			}
			if !isDelta {
				if err := handle(ctx, event); err != nil {
					return err
				}
				continue
			}
			if event.Delta == "" {
				continue
			}
			if text.Len() == 0 {
				pending = event
				timer = time.NewTimer(30 * time.Millisecond)
				tick = timer.C
			}
			text.WriteString(event.Delta)
			if text.Len() >= 4096 {
				if err := flush(ctx); err != nil {
					return err
				}
			}
		}
	}
}
