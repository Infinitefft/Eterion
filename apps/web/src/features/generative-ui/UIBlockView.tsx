import { useChatSubmission } from '@/features/chat/model/ChatSubmission';
import type { MessageId, ThreadId } from '@/service/im/types';
import { useAuthStore } from '@/store/auth-store';
import { useIMStore } from '@/store/im-store';

import { UINodeRenderer } from './UINodeRenderer';
import { buildPrompt } from './utils/buildPrompt';
import { validateFields } from './utils/validateFields';

import type { ButtonNode } from './types/nodes/button';
import type { UIBlock, UIState } from './types/ui-block';

export function UIBlockView({ block, threadId, messageId }: {
  block: UIBlock; threadId: ThreadId; messageId: MessageId;
}) {
  const interaction = useIMStore((state) => state.detailsByThread[threadId]?.uiInteractions?.[messageId]?.[block.id]);
  const submission = useChatSubmission();
  const errors = interaction && block.tree ? validateFields(block.tree, interaction.values) : {};

  function handleStateChange(key: string, value: UIState[string]) {
    useIMStore.getState().updateUIField(threadId, messageId, block.id, key, value);
  }

  async function handleSubmit(button: ButtonNode) {
    if (!submission.canSend || !interaction || !block.tree) return;
    const store = useIMStore.getState();
    store.setUISubmitError(threadId, messageId, block.id, null);
    store.touchUIFields(threadId, messageId, block.id, button.keys);
    // 从 Store 取点击时的值，后到的结构更新不会覆盖用户输入。
    const current = store.detailsByThread[threadId]?.uiInteractions?.[messageId]?.[block.id];
    if (!current) return;
    const currentErrors = validateFields(block.tree, current.values);
    if (button.keys.some((key) => currentErrors[key] !== undefined)) return;
    const version = useAuthStore.getState().sessionVersion;
    try {
      const text = buildPrompt(button, current.values);
      const pending = submission.send(text);
      if (pending) await pending;
    } catch (error) {
      if (useAuthStore.getState().sessionVersion !== version || useIMStore.getState().activeThreadId !== threadId) return;
      useIMStore.getState().setUISubmitError(threadId, messageId, block.id,
        error instanceof Error ? error.message : '提交失败，请稍后重试');
    }
  }

  if (!block.tree || !interaction) return null;
  return <>
    <UINodeRenderer node={block.tree} state={interaction.values} touched={interaction.touched}
      errors={errors} onStateChange={handleStateChange} isStreaming={!submission.canSend}
      onSubmit={(button) => { void handleSubmit(button); }} />
    {interaction.submitError !== null && <p className='chat-message-status is-error' role='alert'>{interaction.submitError}</p>}
  </>;
}
