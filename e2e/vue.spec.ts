import { test, expect } from '@playwright/test'

// See here how to get started:
// https://playwright.dev/docs/intro
test('visits the app root url', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('h1')).toHaveText('Dashboard')
  await expect(page.getByRole('link', { name: 'Configurações' })).toBeVisible()
  await expect(page.getByText('Total de Bens')).toBeVisible()

  await page.getByRole('link', { name: 'Setores' }).click()
  await page.getByRole('button', { name: 'Novo Setor' }).click()
  await page.locator('input[name="nome"]').fill('TI')
  await page.locator('input[name="codigo"]').fill('TI')
  await page.locator('input[name="responsavel"]').fill('Maria')
  await page.getByRole('button', { name: 'Salvar Setor' }).click()
  await expect(page.getByText('1 setores cadastrados')).toBeVisible()

  await page.getByRole('link', { name: 'Bens' }).click()
  await expect(page.locator('h1')).toHaveText('Bens Patrimoniais')
  await expect(page.getByText('0 bens cadastrados')).toBeVisible()
  await expect(page.getByPlaceholder('Buscar patrimônio...')).toBeVisible()
  await expect(page.getByText('PIA EM INOX COM FOGAO 4 BOCAS')).toHaveCount(0)

  await page.getByRole('button', { name: 'Novo Bem' }).click()
  await expect(page.getByRole('dialog', { name: 'Novo Bem' })).toBeVisible()
  await page.locator('input[name="patrimonio"]').fill('0099')
  await page.locator('input[name="nome"]').fill('Notebook Dell')
  await page.locator('select[name="setor"]').selectOption('TI')
  await page.locator('select[name="estado"]').selectOption('Regular')
  await page.getByRole('button', { name: 'Salvar Bem' }).click()
  await expect(page.getByText('1 bens cadastrados')).toBeVisible()
  await expect(page.getByText('Notebook Dell')).toBeVisible()

  await page.getByRole('link', { name: 'Dashboard' }).click()
  await expect(page.locator('h1')).toHaveText('Dashboard')
})
