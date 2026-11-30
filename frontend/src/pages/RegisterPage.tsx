import { useState, type FormEvent, type ReactNode } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { ApiError } from '../api/client'
import { useRegister } from '../api/queries'
import { PasswordInput } from '../components/ui/PasswordInput'
import { Input } from '../components/ui/Input'
import { buttonStyles } from '../components/ui/buttonStyles'
import { cn } from '../lib/cn'
import { errorMessage } from '../lib/errorMessage'
import { safeNextPath } from '../lib/safeNext'
import { useDocumentTitle } from '../lib/useDocumentTitle'
import { validateRegistration, type RegistrationErrors, type RegistrationValues } from '../lib/validateRegistration'

const EMPTY_VALUES: RegistrationValues = {
  first_name: '',
  last_name: '',
  email: '',
  password: '',
  confirm_password: '',
}

// Wraps a control with its label and an error message that is linked through aria-describedby.
function Field({ id, label, error, hint, children }: { id: string; label: string; error?: string; hint?: string; children: ReactNode }) {
  const errorId = `${id}-error`
  const hintId = `${id}-hint`
  return (
    <div className="flex flex-col gap-1.5 text-sm font-medium">
      <label htmlFor={id}>{label}</label>
      {children}
      {hint && !error && (
        <span id={hintId} className="text-xs font-normal text-muted">
          {hint}
        </span>
      )}
      {error && (
        <span id={errorId} className="text-sm font-normal text-danger-600">
          {error}
        </span>
      )}
    </div>
  )
}

// Registration does not sign the user in, so success returns to the login page with a notice.
export function RegisterPage() {
  useDocumentTitle('Create account')
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const next = safeNextPath(searchParams.get('next'))
  const register = useRegister()
  const [values, setValues] = useState<RegistrationValues>(EMPTY_VALUES)
  const [clientErrors, setClientErrors] = useState<RegistrationErrors>({})

  const apiError = register.error instanceof ApiError ? register.error : null
  const serverErrors: RegistrationErrors = apiError?.details ?? {}
  const fieldError = (key: keyof RegistrationValues) => clientErrors[key] ?? serverErrors[key]
  const formError =
    register.error && !Object.values(serverErrors).some(Boolean)
      ? errorMessage(register.error, 'We could not create your account. Please try again.')
      : null

  const setField = (key: keyof RegistrationValues) => (event: { target: { value: string } }) =>
    setValues((current) => ({ ...current, [key]: event.target.value }))

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const errors = validateRegistration(values)
    setClientErrors(errors)
    if (Object.keys(errors).length > 0) {
      document.getElementById(Object.keys(errors)[0])?.focus()
      return
    }
    register.mutate(
      { ...values, first_name: values.first_name.trim(), last_name: values.last_name.trim(), email: values.email.trim() },
      {
        onSuccess: () => {
          const params = new URLSearchParams({ registered: '1' })
          if (next !== '/') params.set('next', next)
          navigate(`/login?${params}`, { replace: true })
        },
      },
    )
  }

  const loginTo = next === '/' ? '/login' : `/login?${new URLSearchParams({ next })}`

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-6">
      <h1 className="text-3xl font-bold">Create account</h1>
      <form
        onSubmit={handleSubmit}
        noValidate
        aria-busy={register.isPending}
        aria-describedby={formError ? 'register-form-error' : undefined}
        className="flex flex-col gap-5 rounded-xl bg-white p-6 text-ink shadow-md"
      >
        <div className="grid gap-5 sm:grid-cols-2">
          <Field id="first_name" label="First name" error={fieldError('first_name')}>
            <Input
              id="first_name"
              name="first_name"
              autoComplete="given-name"
              required
              value={values.first_name}
              aria-invalid={fieldError('first_name') ? true : undefined}
              aria-describedby={fieldError('first_name') ? 'first_name-error' : undefined}
              onChange={setField('first_name')}
            />
          </Field>
          <Field id="last_name" label="Last name" error={fieldError('last_name')}>
            <Input
              id="last_name"
              name="last_name"
              autoComplete="family-name"
              required
              value={values.last_name}
              aria-invalid={fieldError('last_name') ? true : undefined}
              aria-describedby={fieldError('last_name') ? 'last_name-error' : undefined}
              onChange={setField('last_name')}
            />
          </Field>
        </div>
        <Field id="email" label="Email" error={fieldError('email')}>
          <Input
            id="email"
            type="email"
            name="email"
            autoComplete="email"
            required
            value={values.email}
            aria-invalid={fieldError('email') ? true : undefined}
            aria-describedby={fieldError('email') ? 'email-error' : undefined}
            onChange={setField('email')}
          />
        </Field>
        <Field
          id="password"
          label="Password"
          hint="At least 8 characters."
          error={fieldError('password')}
        >
          <PasswordInput
            id="password"
            name="password"
            autoComplete="new-password"
            required
            value={values.password}
            aria-invalid={fieldError('password') ? true : undefined}
            aria-describedby={fieldError('password') ? 'password-error' : 'password-hint'}
            onChange={setField('password')}
          />
        </Field>
        <Field id="confirm_password" label="Confirm password" error={fieldError('confirm_password')}>
          <PasswordInput
            id="confirm_password"
            name="confirm_password"
            autoComplete="new-password"
            required
            value={values.confirm_password}
            aria-invalid={fieldError('confirm_password') ? true : undefined}
            aria-describedby={fieldError('confirm_password') ? 'confirm_password-error' : undefined}
            onChange={setField('confirm_password')}
          />
        </Field>
        {formError && (
          <p id="register-form-error" role="alert" className="rounded-lg bg-danger-50 p-3 text-sm font-medium text-danger-600">
            {formError}
          </p>
        )}
        <button
          type="submit"
          disabled={register.isPending}
          className={cn(buttonStyles(), 'w-full')}
        >
          {register.isPending ? 'Creating account…' : 'Create account'}
        </button>
      </form>
      <p className="text-center text-sm text-brand-100">
        Already have an account?{' '}
        <Link to={loginTo} className="font-semibold text-accent-300 underline underline-offset-4">
          Sign in
        </Link>
      </p>
    </div>
  )
}
