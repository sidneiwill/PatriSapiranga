import { test, expect } from '@playwright/test'

// See here how to get started:
// https://playwright.dev/docs/intro
test('visits the app root url', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('h1')).toHaveText('Dashboard')
  await expect(page.getByRole('link', { name: 'Configurações' })).toBeVisible()
  await expect(page.getByText('Total de Bens')).toBeVisible()
})
