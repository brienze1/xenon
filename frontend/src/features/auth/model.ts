import type { CompletionSource, EditorDecoration } from '@/shared/ui/code-editor/editor-extensions'

/** What the auth fields need to highlight and complete `{{variables}}`; the host tab (request or collection/folder) supplies it. */
export interface AuthFieldVariables {
  /** Decorations of an auth field by its inspection name (`auth.bearer.token`, `auth.oauth2.tokenRequestParams.0.value`, …). */
  decorationsOf: (field: string) => readonly EditorDecoration[] | undefined
  completionSource: CompletionSource
}
