interface ErrorMessageProps {
  message: string
  onRetry?: () => void
  type?: 'error' | 'warning' | 'info'
}

export default function ErrorMessage({ message, onRetry, type = 'error' }: ErrorMessageProps) {
  const styles = {
    error: 'bg-red-50 border-red-200 text-red-700',
    warning: 'bg-yellow-50 border-yellow-200 text-yellow-700',
    info: 'bg-blue-50 border-blue-200 text-blue-700',
  }

  const icons = {
    error: '❌',
    warning: '⚠️',
    info: 'ℹ️',
  }

  return (
    <div className={`rounded-lg border px-4 py-3 ${styles[type]}`}>
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-start gap-2">
          <span className="text-lg">{icons[type]}</span>
          <div>
            <p className="font-medium">{message}</p>
            {type === 'error' && (
              <p className="mt-1 text-sm opacity-80">
                Please check your connection and try again.
              </p>
            )}
          </div>
        </div>
        {onRetry && (
          <button
            onClick={onRetry}
            className="rounded-lg bg-white px-3 py-1.5 text-sm font-medium shadow-sm transition hover:shadow"
          >
            🔄 Retry
          </button>
        )}
      </div>
    </div>
  )
}
