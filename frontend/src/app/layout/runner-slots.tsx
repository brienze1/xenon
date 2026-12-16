import type { SendResult } from '@/platform/mappers/request'
import type { RunnerSlots } from '@/features/runner/model'
import { RunRowResponse } from './RunRowResponse'

/** The response viewer parts the Runner shows for a result row. */
export const RUNNER_SLOTS: RunnerSlots = { response: (responseKey: string, result: SendResult) => <RunRowResponse responseKey={responseKey} result={result} /> }
