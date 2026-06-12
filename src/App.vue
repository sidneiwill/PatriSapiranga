<script setup lang="ts">
const stats = [
  {
    label: 'Total de Bens',
    value: '5000',
    tone: 'neutral',
    icon: 'inventory_2',
  },
  {
    label: 'Não Localizados',
    value: '0',
    tone: 'danger',
    icon: 'error',
  },
  {
    label: 'Divergências',
    value: '0',
    tone: 'warning',
    icon: 'warning',
  },
  {
    label: 'Movimentações',
    value: '1',
    tone: 'neutral',
    icon: 'local_shipping',
  },
]

const navItems = [
  { label: 'Dashboard', href: '#dashboard', icon: 'dashboard' },
  { label: 'Bens', href: '#bens', icon: 'inventory_2' },
  { label: 'Movimentações', href: '#movimentacoes', icon: 'sync_alt' },
  { label: 'Inventário', href: '#inventario', icon: 'assignment' },
  { label: 'Setores', href: '#setores', icon: 'account_tree' },
  { label: 'Usuários', href: '#usuarios', icon: 'group' },
  { label: 'Configurações', href: '#configuracoes', icon: 'settings' },
]
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar" aria-label="Menu lateral">
      <div class="brand">
        <strong>PatriSapiranga</strong>
        <span>Controle Patrimonial</span>
      </div>

      <nav class="side-nav">
        <a
          v-for="item in navItems"
          :key="item.label"
          class="nav-link"
          :href="item.href"
          :aria-current="item.label === 'Dashboard' ? 'page' : undefined"
        >
          <span class="material-symbols-rounded nav-icon" aria-hidden="true">{{ item.icon }}</span>
          <span>{{ item.label }}</span>
        </a>
      </nav>
    </aside>

    <main class="main-panel">
      <header class="page-header">
        <h1>Dashboard</h1>
        <p>Visão geral do patrimônio</p>
      </header>

      <section class="stats-grid" aria-label="Indicadores do patrimônio">
        <article
          v-for="stat in stats"
          :key="stat.label"
          class="stat-card"
          :class="`stat-card--${stat.tone}`"
        >
          <div>
            <p>{{ stat.label }}</p>
            <strong>{{ stat.value }}</strong>
          </div>

          <span class="material-symbols-rounded stat-icon" aria-hidden="true">
            {{ stat.icon }}
          </span>
        </article>
      </section>
    </main>
  </div>
</template>

<style scoped>
@import url('https://fonts.googleapis.com/css2?family=Material+Symbols+Rounded:opsz,wght,FILL,GRAD@20..48,400,0,0');

:global(*) {
  box-sizing: border-box;
}

:global(body) {
  margin: 0;
  background: #0b0b0b;
  color: #f3f3f3;
  font-family:
    Inter,
    ui-sans-serif,
    system-ui,
    -apple-system,
    BlinkMacSystemFont,
    'Segoe UI',
    sans-serif;
}

:global(a) {
  color: inherit;
}

.app-shell {
  display: grid;
  grid-template-columns: 214px minmax(0, 1fr);
  min-height: 100vh;
  background: #0b0b0b;
}

.sidebar {
  min-height: 100vh;
  border-right: 1px solid #343434;
  background: #191919;
}

.brand {
  display: flex;
  min-height: 76px;
  flex-direction: column;
  justify-content: center;
  gap: 3px;
  border-bottom: 1px solid #343434;
  padding: 16px 10px;
}

.brand strong {
  color: #dfa928;
  font-size: 18px;
  line-height: 1.15;
}

.brand span {
  color: #c7c3bd;
  font-size: 13px;
}

.side-nav {
  padding-top: 17px;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 33px;
  padding: 0 14px;
  color: #c7c3bd;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
}

.nav-link:hover {
  color: #f2f2f2;
}

.material-symbols-rounded {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  font-family: 'Material Symbols Rounded';
  font-feature-settings: 'liga';
  font-style: normal;
  font-weight: 400;
  line-height: 1;
  text-transform: none;
  white-space: nowrap;
  word-wrap: normal;
  direction: ltr;
  -webkit-font-smoothing: antialiased;
}

.nav-icon {
  width: 16px;
  font-size: 18px;
}

.main-panel {
  min-width: 0;
  background: #0b0b0b;
}

.page-header {
  min-height: 100px;
  border-bottom: 1px solid #343434;
  background: #191919;
  padding: 20px 24px;
}

.page-header h1 {
  margin: 0 0 4px;
  font-size: 24px;
  line-height: 1.25;
}

.page-header p {
  margin: 0;
  color: #c7c3bd;
  font-size: 15px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(185px, 1fr));
  gap: 12px;
  padding: 24px;
}

.stat-card {
  display: flex;
  min-height: 91px;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #191919;
  padding: 16px;
}

.stat-card--danger {
  border-color: #4b211f;
}

.stat-card p {
  margin: 0 0 8px;
  color: #c7c3bd;
  font-size: 13px;
}

.stat-card strong {
  color: #eeeeee;
  font-size: 25px;
  line-height: 1;
}

.stat-card--danger strong {
  color: #ac2824;
}

.stat-card--warning strong {
  color: #d9a328;
}

.stat-icon {
  flex: 0 0 auto;
  color: #aa7d1d;
  font-size: 34px;
}

.stat-card--danger .stat-icon {
  color: #8f2421;
}

@media (max-width: 900px) {
  .app-shell {
    grid-template-columns: 1fr;
  }

  .sidebar {
    min-height: auto;
    border-right: 0;
  }

  .brand {
    min-height: 64px;
  }

  .side-nav {
    border-bottom: 1px solid #343434;
    padding: 8px 0;
  }

  .stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: 16px;
  }
}

@media (max-width: 520px) {
  .stats-grid {
    grid-template-columns: 1fr;
  }
}
</style>
