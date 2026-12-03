import { Fragment, memo } from 'react';

import { isRunActive } from '@/features/chat/model/chatSelectors';
import { UIBlockView } from '@/features/generative-ui/UIBlockView';
import type { MessageState, RunState, ThreadId } from '@/service/im/types';
import { useIMStore } from '@/store/im-store';

import { ThinkingIndicator } from './agent/ThinkingIndicator';
import { CopyTextButton } from './CopyTextButton';
import { StreamingMarkdown } from './StreamingMarkdown';

const EMPTY_MESSAGES: MessageState[] = [];
const EMPTY_RUNS: RunState[] = [];
interface MessageProps { message: MessageState }

function getUserMessageStatus(message: MessageState): string | null {
  switch (message.status) {
    case 'sending':
      return '发送中';
    case 'streaming':
    case 'completed':
      return null;
    case 'failed':
      return message.error?.message || '发送失败';
    case 'cancelled':
      return '发送已取消';
  }
}

/** 用户消息正文和发送终态。重试能力留给后续 Command 层。 */
const UserMessage = memo(function UserMessageView({ message }: MessageProps) {
  const statusText = getUserMessageStatus(message);
  const isError = message.status === 'failed';

  return (
    <article className='chat-message-row chat-message-row-user' data-status={message.status}>
      <div className='chat-user-message'>
        <p className='chat-message-text'>{message.content}</p>

        {statusText ? (
          <span
            className={isError ? 'chat-message-status is-error' : 'chat-message-status'}
            role={isError ? 'alert' : undefined}
          >
            {statusText}
          </span>
        ) : null}
      </div>
      <div className='chat-user-message-actions'>
        <CopyTextButton text={message.content} label='复制问题' />
      </div>
    </article>
  );
});

function getAssistantStatus(message: MessageState): string | null {
  switch (message.status) {
    case 'sending':
    case 'streaming':
    case 'completed':
      return null;
    case 'failed':
      return message.error?.message || '回答生成失败';
    case 'cancelled':
      return '已停止生成';
  }
}


const AssistantMessage = memo(function AssistantMessageView({ message }: MessageProps) {
  const streaming = message.status === 'streaming';
  const statusText = getAssistantStatus(message);
  const parts = message.parts;
  const hasVisibleContent = parts === null ? Boolean(message.content) :
    parts.some((part) => part.type === 'text' ? Boolean(part.text) : part.block.tree !== null);
  return <article className='chat-message-row chat-message-row-assistant' data-status={message.status} aria-busy={streaming}>
    <div className='chat-assistant-content'>
      {message.contextTruncated && <p className='chat-message-status' role='status'>
        为继续处理任务，已舍弃部分较早上下文；原始聊天记录仍保留。
      </p>}
      {parts === null ? (message.content && <div className='chat-message-text'>
        <StreamingMarkdown content={message.content} streaming={streaming} />
      </div>) : parts.map((part, index) => part.type === 'text' ? (
        <div className='chat-message-text' key={`text-${index}`}>
          <StreamingMarkdown content={part.text} streaming={streaming && index === parts.length - 1} />
        </div>
      ) : <UIBlockView key={`ui-${part.id}`} block={part.block} threadId={message.threadId} messageId={message.id} />)}
      {streaming && !hasVisibleContent && <p className='chat-assistant-thinking'><ThinkingIndicator /></p>}
      {message.contentWarnings?.map((warning, index) => <p key={index} className='chat-message-status' role='status'>{warning.message}</p>)}
      {statusText && <span className={message.status === 'failed' ? 'chat-message-status is-error' : 'chat-message-status'}
        role={message.status === 'failed' ? 'alert' : undefined}>{statusText}</span>}
    </div>
  </article>;
});

// 仅展示消息正文；Agent 过程继续由 IM 接收并保存，留给独立区域使用。
export function ChatMessageList({ threadId }: { threadId: ThreadId }) {
  const messages = useIMStore((state) => state.detailsByThread[threadId]?.messages ?? EMPTY_MESSAGES);
  const runs = useIMStore((state) => state.detailsByThread[threadId]?.runs ?? EMPTY_RUNS);
  if (!messages.length) return <div className='chat-message-empty'><span>等待第一条消息</span><p>新对话的首条消息会在这里自动出现。</p></div>;
  const outputIds = new Set(messages.filter((message) => message.role === 'assistant').map((message) => message.id));
  return <div className='chat-message-list' role='log' aria-label='会话消息'>
    {messages.map((message, index) => {
      if (message.role === 'assistant') return <AssistantMessage key={message.id} message={message} />;
      const run = runs.find((item) => item.inputMessageId === message.id);
      const waiting = run ? !outputIds.has(run.outputMessageId) && isRunActive(run.status) :
        index === messages.length - 1 && (message.status === 'sending' || message.status === 'completed');
      const error = run && !outputIds.has(run.outputMessageId) && (run.status === 'failed' || run.status === 'cancelled') ?
        run.error?.message ?? (run.status === 'cancelled' ? '已停止生成' : '回答生成失败') : null;
      return <Fragment key={message.id}>
        <UserMessage message={message} />
        {(waiting || error) && <article className='chat-message-row chat-message-row-assistant' aria-live='polite'>
          <div className='chat-assistant-content'>{waiting ?
            <p className='chat-assistant-thinking'><ThinkingIndicator /></p> :
            <p className='chat-message-status'>{error}</p>}</div>
        </article>}
      </Fragment>;
    })}
  </div>;
}
