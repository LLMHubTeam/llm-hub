import type { TaskPluginOption } from '../api'
import { CHANNEL_TYPE_OPTIONS, CHANNEL_TYPE_TASK_PLUGIN } from '../constants'

// These task-only legacy types are replaced by plugins, not extended by them.
export const LEGACY_TASK_PLUGIN_KEYS: Readonly<
  Partial<Record<number, string>>
> = {
  36: 'sunoapi',
  50: 'kling',
  51: 'jimeng',
  52: 'vidu',
  54: 'doubao',
  55: 'sora',
}

export function supportsChannelPluginExtensions(channelType: number): boolean {
  return (
    channelType !== CHANNEL_TYPE_TASK_PLUGIN &&
    !LEGACY_TASK_PLUGIN_KEYS[channelType] &&
    CHANNEL_TYPE_OPTIONS.some((option) => option.value === channelType)
  )
}

export function getChannelPluginExtensions(
  channelType: number,
  plugins: TaskPluginOption[]
): TaskPluginOption[] {
  if (!supportsChannelPluginExtensions(channelType)) return []
  return plugins.filter((plugin) => plugin.channelTypes?.includes(channelType))
}
