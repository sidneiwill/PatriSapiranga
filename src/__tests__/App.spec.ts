import { beforeEach, describe, expect, it, vi } from 'vitest'

import { flushPromises, mount } from '@vue/test-utils'
import App from '../App.vue'
import type { AssetItem, DepartmentItem } from '../api'

const headers = { 'Content-Type': 'application/json' }

function jsonResponse(body: unknown, status = 200) {
  return Promise.resolve(new Response(JSON.stringify(body), { status, headers }))
}

function emptyResponse(status = 204) {
  return Promise.resolve(new Response(null, { status }))
}

function createFetchMock(seed?: { departments?: DepartmentItem[]; assets?: AssetItem[] }) {
  const departments = [...(seed?.departments ?? [])]
  const assets = [...(seed?.assets ?? [])]
  let nextDepartment = 1
  let nextAsset = 1

  return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method ?? 'GET'
    const body = init?.body ? JSON.parse(String(init.body)) : undefined

    if (url === '/api/login' && method === 'POST') {
      return jsonResponse(
        { authenticated: body.password === 'admin' },
        body.password === 'admin' ? 200 : 401,
      )
    }

    if (url === '/api/departments' && method === 'GET') {
      return jsonResponse(departments)
    }

    if (url === '/api/assets' && method === 'GET') {
      return jsonResponse(assets)
    }

    if (url === '/api/departments' && method === 'POST') {
      const department = {
        id: `department-${nextDepartment++}`,
        nome: body.nome,
        codigo: body.codigo,
        responsavel: body.responsavel,
      }
      departments.unshift(department)
      return jsonResponse(department, 201)
    }

    if (url.startsWith('/api/departments/') && method === 'PUT') {
      const parts = url.split('/')
      const id = parts[parts.length - 1]
      const index = departments.findIndex((department) => department.id === id)
      const department = { ...departments[index], ...body }
      departments[index] = department
      assets.forEach((asset) => {
        if (asset.department_id === department.id) asset.setor = department.nome
      })
      return jsonResponse(department)
    }

    if (url.startsWith('/api/departments/') && method === 'DELETE') {
      const parts = url.split('/')
      const id = parts[parts.length - 1]
      if (assets.some((asset) => asset.department_id === id)) {
        return jsonResponse(
          { error: 'Este setor possui bens vinculados. Mova ou edite os bens antes de excluir.' },
          409,
        )
      }
      const index = departments.findIndex((department) => department.id === id)
      departments.splice(index, 1)
      return emptyResponse()
    }

    if (url === '/api/assets' && method === 'POST') {
      const department = departments.find((item) => item.id === body.department_id)
      const asset = {
        id: `asset-${nextAsset++}`,
        patrimonio: body.patrimonio,
        nome: body.nome,
        department_id: body.department_id,
        setor: department?.nome ?? '',
        estado: body.estado,
      }
      assets.unshift(asset)
      return jsonResponse(asset, 201)
    }

    if (url.startsWith('/api/assets/') && method === 'PUT') {
      const parts = url.split('/')
      const id = parts[parts.length - 1]
      const index = assets.findIndex((asset) => asset.id === id)
      const department = departments.find((item) => item.id === body.department_id)
      const asset = { ...assets[index], ...body, setor: department?.nome ?? '' }
      assets[index] = asset
      return jsonResponse(asset)
    }

    if (url.startsWith('/api/assets/') && method === 'DELETE') {
      const parts = url.split('/')
      const id = parts[parts.length - 1]
      const index = assets.findIndex((asset) => asset.id === id)
      assets.splice(index, 1)
      return emptyResponse()
    }

    return jsonResponse({ error: 'not found' }, 404)
  })
}

describe('App', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('shows login when the API has no active session', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => jsonResponse({ error: 'Sessao obrigatoria.' }, 401)),
    )

    const wrapper = mount(App)
    await flushPromises()

    expect(wrapper.text()).toContain('Acesso administrativo')
    expect(wrapper.find('form[aria-label="Login administrativo"]').exists()).toBe(true)
  })

  it('loads dashboard data from the backend', async () => {
    vi.stubGlobal(
      'fetch',
      createFetchMock({
        departments: [{ id: 'department-1', nome: 'TI', codigo: 'TI', responsavel: 'Maria' }],
        assets: [
          {
            id: 'asset-1',
            patrimonio: '1234',
            nome: 'Projetor Epson',
            department_id: 'department-1',
            setor: 'TI',
            estado: 'Bom',
          },
        ],
      }),
    )

    const wrapper = mount(App)
    await flushPromises()

    expect(wrapper.text()).toContain('Dashboard')
    expect(wrapper.text()).toContain('Total de Bens')
    expect(wrapper.text()).toContain('1')

    await wrapper.get('a[href="#bens"]').trigger('click')
    expect(wrapper.text()).toContain('Projetor Epson')
    expect(wrapper.text()).toContain('TI')
  })

  it('creates departments and assets through the API', async () => {
    vi.stubGlobal('fetch', createFetchMock())
    const wrapper = mount(App)
    await flushPromises()

    await wrapper.get('a[href="#setores"]').trigger('click')
    await wrapper.get('button.primary-button').trigger('click')
    await wrapper.get('input[name="nome"]').setValue('UBS Floresta')
    await wrapper.get('input[name="codigo"]').setValue('UBS-FLO')
    await wrapper.get('input[name="responsavel"]').setValue('Maria')
    await wrapper.get('form[aria-label="Adicionar setor"]').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('1 setores cadastrados')
    expect(wrapper.text()).toContain('UBS Floresta')

    await wrapper.get('a[href="#bens"]').trigger('click')
    await wrapper.get('button.primary-button').trigger('click')
    expect(wrapper.get('select[name="department_id"]').text()).toContain('UBS Floresta')

    await wrapper.get('input[name="patrimonio"]').setValue('0099')
    await wrapper.get('input[name="nome"]').setValue('Notebook Dell')
    await wrapper.get('select[name="department_id"]').setValue('department-1')
    await wrapper.get('select[name="estado"]').setValue('Regular')
    await wrapper.get('form[aria-label="Adicionar bem patrimonial"]').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('1 bens cadastrados')
    expect(wrapper.text()).toContain('Patrimônio 0099')
    expect(wrapper.text()).toContain('Notebook Dell')
    expect(wrapper.text()).toContain('UBS Floresta')
  })

  it('blocks department deletion when the backend reports linked assets', async () => {
    vi.stubGlobal(
      'fetch',
      createFetchMock({
        departments: [{ id: 'department-1', nome: 'TI', codigo: 'TI', responsavel: 'Maria' }],
        assets: [
          {
            id: 'asset-1',
            patrimonio: '1234',
            nome: 'Projetor Epson',
            department_id: 'department-1',
            setor: 'TI',
            estado: 'Bom',
          },
        ],
      }),
    )
    const wrapper = mount(App)
    await flushPromises()

    await wrapper.get('a[href="#setores"]').trigger('click')
    await wrapper.get('button[aria-label="Excluir TI"]').trigger('click')
    await wrapper.get('[role="alertdialog"] .danger-button').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Este setor possui bens vinculados')
    expect(wrapper.text()).toContain('TI')
  })

  it('filters assets and departments from API data', async () => {
    vi.stubGlobal(
      'fetch',
      createFetchMock({
        departments: [
          { id: 'department-1', nome: 'Educação', codigo: 'EDU', responsavel: 'Maria' },
          { id: 'department-2', nome: 'Tecnologia', codigo: 'TI', responsavel: 'João' },
        ],
        assets: [
          {
            id: 'asset-1',
            patrimonio: '1234',
            nome: 'Projetor Epson',
            department_id: 'department-1',
            setor: 'Educação',
            estado: 'Bom',
          },
          {
            id: 'asset-2',
            patrimonio: '5678',
            nome: 'Notebook Dell',
            department_id: 'department-2',
            setor: 'Tecnologia',
            estado: 'Regular',
          },
        ],
      }),
    )
    const wrapper = mount(App)
    await flushPromises()

    await wrapper.get('a[href="#bens"]').trigger('click')
    await wrapper
      .get('input[placeholder="Buscar por patrimônio, descrição, setor ou estado"]')
      .setValue('notebook')
    expect(wrapper.text()).toContain('Notebook Dell')
    expect(wrapper.text()).not.toContain('Projetor Epson')

    await wrapper.get('a[href="#setores"]').trigger('click')
    await wrapper
      .get('input[placeholder="Buscar por setor, código ou responsável"]')
      .setValue('maria')
    expect(wrapper.text()).toContain('Educação')
    expect(wrapper.text()).not.toContain('Tecnologia')
  })
})
