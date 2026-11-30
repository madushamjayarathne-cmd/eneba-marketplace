import { useState, type FormEvent } from 'react'
import { ApiError } from '../api/client'
import { useCurrentUser, useUpdateProfile } from '../api/queries'
import { Input } from '../components/ui/Input'
import { buttonStyles } from '../components/ui/buttonStyles'
import { errorMessage } from '../lib/errorMessage'
import { fullName, initials } from '../lib/userDisplay'
import { useDocumentTitle } from '../lib/useDocumentTitle'
import { validateProfile, type ProfileErrors, type ProfileValues } from '../lib/validateRegistration'

// Only names are editable. Email changes need a verified email workflow that this app does not have.
export function AccountSettingsPage() {
  useDocumentTitle('Account settings')
  const me = useCurrentUser()
  const update = useUpdateProfile()
  const user = me.data ?? null
  const [editing, setEditing] = useState(false)
  const [values, setValues] = useState<ProfileValues>({ first_name: user?.first_name ?? '', last_name: user?.last_name ?? '' })
  const [clientErrors, setClientErrors] = useState<ProfileErrors>({})
  const [saved, setSaved] = useState(false)

  if (!user) return null
  // Values are seeded when editing starts, so the form always begins from the saved profile.
  const startEditing = () => {
    setValues({ first_name: user.first_name, last_name: user.last_name })
    setSaved(false)
    setEditing(true)
  }

  const apiError = update.error instanceof ApiError ? update.error : null
  const serverErrors: ProfileErrors = apiError?.details ?? {}
  const fieldError = (key: keyof ProfileValues) => clientErrors[key] ?? serverErrors[key]
  const formError =
    update.error && !Object.values(serverErrors).some(Boolean)
      ? errorMessage(update.error, 'We could not save your changes. Please try again.')
      : null

  const cancel = () => {
    setEditing(false)
    setClientErrors({})
    setValues({ first_name: user.first_name, last_name: user.last_name })
    update.reset()
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setSaved(false)
    const errors = validateProfile(values)
    setClientErrors(errors)
    if (Object.keys(errors).length > 0) {
      document.getElementById(Object.keys(errors)[0])?.focus()
      return
    }
    update.mutate(
      { first_name: values.first_name.trim(), last_name: values.last_name.trim() },
      {
        onSuccess: () => {
          setEditing(false)
          setSaved(true)
        },
      },
    )
  }

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col gap-6">
      <h1 className="text-3xl font-bold">Account settings</h1>

      <section aria-labelledby="profile-heading" className="flex flex-col gap-6 rounded-xl bg-white p-6 text-ink shadow-md">
        <div className="flex items-center gap-4">
          <span
            aria-hidden="true"
            className="grid size-16 shrink-0 place-items-center rounded-full bg-accent-400 text-xl font-bold text-ink"
          >
            {initials(user)}
          </span>
          <div className="min-w-0">
            <h2 id="profile-heading" className="truncate text-xl font-bold">
              {fullName(user)}
            </h2>
            <p className="truncate text-sm text-muted">{user.email}</p>
          </div>
        </div>

        {saved && (
          <p role="status" className="rounded-lg bg-success-50 p-3 text-sm font-medium text-success-700">
            Your profile has been updated.
          </p>
        )}

        {editing ? (
          <form onSubmit={handleSubmit} noValidate aria-busy={update.isPending} className="flex flex-col gap-5">
            <div className="grid gap-5 sm:grid-cols-2">
              <div className="flex flex-col gap-1.5 text-sm font-medium">
                <label htmlFor="first_name">First name</label>
                <Input
                  id="first_name"
                  name="first_name"
                  autoComplete="given-name"
                  required
                  value={values.first_name}
                  aria-invalid={fieldError('first_name') ? true : undefined}
                  aria-describedby={fieldError('first_name') ? 'first_name-error' : undefined}
                  onChange={(event) => setValues((current) => ({ ...current, first_name: event.target.value }))}
                />
                {fieldError('first_name') && (
                  <span id="first_name-error" className="text-sm font-normal text-danger-600">
                    {fieldError('first_name')}
                  </span>
                )}
              </div>
              <div className="flex flex-col gap-1.5 text-sm font-medium">
                <label htmlFor="last_name">Last name</label>
                <Input
                  id="last_name"
                  name="last_name"
                  autoComplete="family-name"
                  required
                  value={values.last_name}
                  aria-invalid={fieldError('last_name') ? true : undefined}
                  aria-describedby={fieldError('last_name') ? 'last_name-error' : undefined}
                  onChange={(event) => setValues((current) => ({ ...current, last_name: event.target.value }))}
                />
                {fieldError('last_name') && (
                  <span id="last_name-error" className="text-sm font-normal text-danger-600">
                    {fieldError('last_name')}
                  </span>
                )}
              </div>
            </div>
            {formError && (
              <p role="alert" className="rounded-lg bg-danger-50 p-3 text-sm font-medium text-danger-600">
                {formError}
              </p>
            )}
            <div className="flex flex-col gap-3 sm:flex-row sm:justify-end">
              <button type="button" onClick={cancel} disabled={update.isPending} className={buttonStyles('secondary')}>
                Cancel
              </button>
              <button type="submit" disabled={update.isPending} className={buttonStyles()}>
                {update.isPending ? 'Saving…' : 'Save changes'}
              </button>
            </div>
          </form>
        ) : (
          <div className="flex flex-col gap-5">
            <dl className="grid gap-4 sm:grid-cols-2">
              <div>
                <dt className="text-sm font-medium text-muted">First name</dt>
                <dd className="font-semibold">{user.first_name || '—'}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-muted">Last name</dt>
                <dd className="font-semibold">{user.last_name || '—'}</dd>
              </div>
              <div className="sm:col-span-2">
                <dt className="text-sm font-medium text-muted">Email address</dt>
                <dd className="break-all font-semibold">{user.email}</dd>
                <dd className="text-xs text-muted">Email cannot be changed here.</dd>
              </div>
            </dl>
            <div className="flex justify-end">
              <button
                type="button"
                onClick={startEditing}
                className={buttonStyles('secondary')}
              >
                Edit profile
              </button>
            </div>
          </div>
        )}
      </section>
    </div>
  )
}
