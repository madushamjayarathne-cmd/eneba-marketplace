import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { AccountMenu } from './AccountMenu'

const signedInUser = { id: '1', email: 'buyer@example.test', first_name: 'Ada', last_name: 'Lovelace' }

function renderMenu(onSignOut = vi.fn()) {
  render(
    <MemoryRouter>
      <AccountMenu user={signedInUser} signingOut={false} onSignOut={onSignOut} />
    </MemoryRouter>,
  )
  return { onSignOut, trigger: screen.getByRole('button', { name: /account menu/i }) }
}

describe('AccountMenu', () => {
  it('opens from the trigger and closes on Escape, returning focus to the trigger', async () => {
    const user = userEvent.setup()
    const { trigger } = renderMenu()

    await user.click(trigger)
    expect(trigger).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByRole('link', { name: /my orders/i })).toBeVisible()

    await user.keyboard('{Escape}')
    expect(trigger).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByRole('link', { name: /my orders/i })).not.toBeInTheDocument()
    expect(trigger).toHaveFocus()
  })

  it('closes when the user clicks outside', async () => {
    const user = userEvent.setup()
    const { trigger } = renderMenu()

    await user.click(trigger)
    await user.click(document.body)
    expect(trigger).toHaveAttribute('aria-expanded', 'false')
  })

  it('shows the full name, email and initials, and links to settings', async () => {
    const user = userEvent.setup()
    const { trigger } = renderMenu()

    await user.click(trigger)
    expect(screen.getByText('Ada Lovelace')).toBeVisible()
    expect(screen.getByText('buyer@example.test')).toBeVisible()
    expect(trigger).toHaveTextContent('AL')
    expect(screen.getByRole('link', { name: /settings/i })).toHaveAttribute('href', '/account/settings')
  })

  it('moves focus between items with the arrow keys', async () => {
    const user = userEvent.setup()
    const { trigger } = renderMenu()

    await user.click(trigger)
    screen.getByRole('link', { name: /my orders/i }).focus()
    await user.keyboard('{ArrowDown}')
    expect(screen.getByRole('link', { name: /settings/i })).toHaveFocus()
    await user.keyboard('{ArrowUp}{ArrowUp}')
    expect(screen.getByRole('button', { name: /sign out/i })).toHaveFocus()
  })

  it('calls onSignOut when Sign out is chosen', async () => {
    const user = userEvent.setup()
    const { trigger, onSignOut } = renderMenu()

    await user.click(trigger)
    await user.click(screen.getByRole('button', { name: /sign out/i }))
    expect(onSignOut).toHaveBeenCalledTimes(1)
  })
})
