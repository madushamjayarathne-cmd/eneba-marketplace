import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { ApiError } from '../api/client'
import { useLogin } from '../api/queries'
import { Input } from '../components/ui/Input'
import { buttonStyles } from '../components/ui/buttonStyles'
import { cn } from '../lib/cn'
import { errorMessage } from '../lib/errorMessage'
import { safeNextPath } from '../lib/safeNext'
import { useDocumentTitle } from '../lib/useDocumentTitle'

export function LoginPage() {
  useDocumentTitle('Log in')
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const next = safeNextPath(searchParams.get('next'))
  const registered = searchParams.get('registered') === '1'
  const login = useLogin()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    login.mutate({ email: email.trim(), password }, { onSuccess: () => navigate(next, { replace: true }) })
  }

  const invalidCredentials = login.error instanceof ApiError && login.error.code === 'INVALID_CREDENTIALS'
  const errorText = login.error
    ? invalidCredentials
      ? 'Email or password is incorrect.'
      : errorMessage(login.error, 'We could not log you in. Please try again.')
    : null

  const registerTo = next === '/' ? '/register' : `/register?${new URLSearchParams({ next })}`

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-6">
      <h1 className="text-3xl font-bold">Log in</h1>
      {registered && (
        <p role="status" className="rounded-lg bg-success-50 p-3 text-sm font-medium text-success-700">
          Account created. Log in to continue.
        </p>
      )}
      <form
        onSubmit={handleSubmit}
        aria-busy={login.isPending}
        aria-describedby={errorText ? 'login-error' : undefined}
        className="flex flex-col gap-5 rounded-xl bg-white p-6 text-ink shadow-md"
      >
        <label className="flex flex-col gap-1.5 text-sm font-medium">
          Email
          <Input
            type="email"
            name="email"
            autoComplete="email"
            required
            value={email}
            onChange={(event) => setEmail(event.target.value)}
          />
        </label>
        <label className="flex flex-col gap-1.5 text-sm font-medium">
          Password
          <Input
            type="password"
            name="password"
            autoComplete="current-password"
            required
            value={password}
            onChange={(event) => setPassword(event.target.value)}
          />
        </label>
        {errorText && (
          <p id="login-error" role="alert" className="rounded-lg bg-danger-50 p-3 text-sm font-medium text-danger-600">
            {errorText}
          </p>
        )}
        <button type="submit" disabled={login.isPending} className={cn(buttonStyles(), 'w-full')}>
          {login.isPending ? 'Logging in…' : 'Log in'}
        </button>
      </form>
      <p className="text-center text-sm text-brand-100">
        New here?{' '}
        <Link to={registerTo} className="font-semibold text-accent-300 underline underline-offset-4">
          Create an account
        </Link>
      </p>
    </div>
  )
}
