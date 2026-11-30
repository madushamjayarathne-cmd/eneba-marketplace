import { expect, test } from '@playwright/test'

// Customer purchase journey against the dedicated *_test database (see playwright.config.ts).
// Registration, checkout and order history are asserted through the UI, not by reading the database.
const PASSWORD = 'correct-horse-battery'

test('register, buy a digital key and see it in order history', async ({ page }) => {
  const email = `e2e-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@example.test`

  await test.step('register a new account', async () => {
    await page.goto('/register')
    await page.getByLabel('First name', { exact: true }).fill('Grace')
    await page.getByLabel('Last name', { exact: true }).fill('Hopper')
    await page.getByLabel('Email', { exact: true }).fill(email)
    await page.getByLabel('Password', { exact: true }).fill(PASSWORD)
    await page.getByLabel('Confirm password', { exact: true }).fill(PASSWORD)
    await page.getByRole('button', { name: 'Create account' }).click()
    await expect(page.getByRole('status')).toContainText('Account created')
  })

  await test.step('sign in', async () => {
    await page.getByLabel('Email', { exact: true }).fill(email)
    await page.getByLabel('Password', { exact: true }).fill(PASSWORD)
    await page.getByRole('button', { name: 'Log in' }).click()
    await expect(page.getByRole('button', { name: 'Account menu for Grace Hopper' })).toBeVisible()
  })

  await test.step('search for a product', async () => {
    await page.goto('/store')
    const search = page.getByRole('combobox', { name: 'Search products' })
    await search.fill('ember tides')
    await search.press('Enter')
    await expect(page.getByRole('heading', { name: /results/i })).toBeVisible()
    await page.getByRole('link', { name: 'Ember Tides' }).first().click()
  })

  await test.step('compare offers and add one to the cart', async () => {
    await expect(page.getByRole('heading', { name: 'Ember Tides', level: 1 })).toBeVisible()
    const addButtons = page.getByRole('button', { name: 'Add to cart' })
    await expect(addButtons.first()).toBeVisible()
    expect(await addButtons.count()).toBeGreaterThanOrEqual(2)
    await addButtons.first().click()
    await expect(page.getByRole('link', { name: 'Cart, 1 item', exact: true })).toBeVisible()
  })

  await test.step('pay with the simulated approval and receive a key', async () => {
    await page.getByRole('link', { name: 'Cart, 1 item', exact: true }).click()
    await page.getByRole('link', { name: 'Proceed to checkout' }).click()
    await expect(page.getByRole('radio', { name: /Approve payment/ })).toBeChecked()
    await page.getByRole('button', { name: 'Place order' }).click()

    await expect(page).toHaveURL(/\/orders\/[^/]+$/)
    await expect(page.locator('code').first()).toBeVisible({ timeout: 15_000 })
  })

  await test.step('view the order in order history', async () => {
    await page.goto('/orders')
    await page.getByRole('link', { name: /order/i }).first().click()
    await expect(page.locator('code').first()).toBeVisible()
  })
})
