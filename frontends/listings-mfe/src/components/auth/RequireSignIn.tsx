import { Button } from '../ui'
import { signInWithShell, type ShellProps } from '../../lib/shellAuth'

type RequireSignInProps = {
  shellProps?: ShellProps
  title: string
  description: string
}

export function RequireSignIn({ shellProps, title, description }: RequireSignInProps) {
  return (
    <main className="min-h-screen bg-background text-foreground flex items-center justify-center px-6">
      <div className="max-w-md rounded-2xl border border-border bg-card p-8 text-center shadow-sm">
        <h1 className="text-2xl font-semibold">{title}</h1>
        <p className="mt-3 text-sm text-muted-foreground">{description}</p>
        <Button className="mt-6" onClick={() => void signInWithShell(shellProps)}>
          Sign In
        </Button>
      </div>
    </main>
  )
}
