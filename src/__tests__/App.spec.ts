import { describe, it, expect } from 'vitest'

import { mount } from '@vue/test-utils'
import App from '../App.vue'

describe('App', () => {
  it('renders the patrimonial dashboard shell', () => {
    const wrapper = mount(App)
    expect(wrapper.text()).toContain('PatriSapiranga')
    expect(wrapper.text()).toContain('Dashboard')
    expect(wrapper.text()).toContain('Bens')
    expect(wrapper.text()).toContain('Movimentações')
    expect(wrapper.text()).toContain('Inventário')
    expect(wrapper.text()).toContain('Setores')
    expect(wrapper.text()).toContain('Usuários')
    expect(wrapper.text()).toContain('Configurações')
    expect(wrapper.text()).toContain('Total de Bens')
  })
})
