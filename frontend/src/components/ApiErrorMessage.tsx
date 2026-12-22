import { ApiError } from '@/api/client'
import { useCopyTooltip } from '@/hooks/useCopyTooltip'
import { useI18n } from '@/i18n/I18nProvider'
import { Check, Copy } from 'lucide-react'
import { useState } from 'react'

export function ApiErrorMessage({ error, fallback }: { error: unknown; fallback: string }) {
  if (!error) return null

  const supportID = error instanceof ApiError ? error.supportID : ''
  return (
    <div className="flex items-center gap-2">
      <p role="alert">{error instanceof Error ? error.message : fallback}</p>
      {supportID && <CopySupportID key={supportID} supportID={supportID} />}
    </div>
  )
}

function CopySupportID({ supportID }: { supportID: string }) {
  const { t } = useI18n()
  const [status, setStatus] = useState<'idle' | 'copied' | 'failed'>('idle')
  const label = t('apiError.copySupportID')
  const feedback =
    status === 'copied' ? t('apiError.copied') : status === 'failed' ? t('apiError.copyFailed') : ''
  const { handlers, tip } = useCopyTooltip(feedback || label)

  async function copy() {
    try {
      await navigator.clipboard.writeText(supportID)
      setStatus('copied')
    } catch {
      setStatus('failed')
    }
  }

  return (
    <>
      <button
        aria-label={label}
        className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
        type="button"
        onClick={() => void copy()}
        {...handlers}
      >
        {status === 'copied' ? <Check size={15} /> : <Copy size={15} />}
      </button>
      <span role="status" className="sr-only">
        {feedback}
      </span>
      {tip}
    </>
  )
}
