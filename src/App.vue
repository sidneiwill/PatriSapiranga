<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  createAsset as apiCreateAsset,
  createDepartment as apiCreateDepartment,
  deleteAsset as apiDeleteAsset,
  deleteDepartment as apiDeleteDepartment,
  fetchAssets,
  fetchDepartments,
  login,
  updateAsset as apiUpdateAsset,
  updateDepartment as apiUpdateDepartment,
  type AssetFormData,
  type AssetItem,
  type DepartmentFormData,
  type DepartmentItem,
} from './api'
import AssetCard from './components/AssetCard.vue'
import AssetForm from './components/AssetForm.vue'
import DepartmentCard from './components/DepartmentCard.vue'
import DepartmentForm from './components/DepartmentForm.vue'

const activePage = ref('Dashboard')
const isAssetModalOpen = ref(false)
const editingAsset = ref<AssetItem | null>(null)
const assetPendingDeletion = ref<AssetItem | null>(null)
const isDepartmentModalOpen = ref(false)
const editingDepartment = ref<DepartmentItem | null>(null)
const departmentPendingDeletion = ref<DepartmentItem | null>(null)
const assetSearch = ref('')
const departmentSearch = ref('')
const assets = ref<AssetItem[]>([])
const departments = ref<DepartmentItem[]>([])
const isAuthenticated = ref(false)
const loginPassword = ref('')
const isLoggingIn = ref(false)
const isLoadingData = ref(false)
const isSaving = ref(false)
const appError = ref('')
const formError = ref('')

const visibleAssets = computed(() => {
  const query = assetSearch.value.trim().toLocaleLowerCase('pt-BR')
  if (!query) return assets.value

  return assets.value.filter((asset) =>
    [asset.patrimonio, asset.nome, asset.setor, asset.estado].some((value) =>
      value.toLocaleLowerCase('pt-BR').includes(query),
    ),
  )
})

const visibleDepartments = computed(() => {
  const query = departmentSearch.value.trim().toLocaleLowerCase('pt-BR')
  if (!query) return departments.value

  return departments.value.filter((department) =>
    [department.nome, department.codigo, department.responsavel].some((value) =>
      value.toLocaleLowerCase('pt-BR').includes(query),
    ),
  )
})

async function loadData() {
  isLoadingData.value = true
  appError.value = ''
  try {
    const [loadedDepartments, loadedAssets] = await Promise.all([fetchDepartments(), fetchAssets()])
    departments.value = loadedDepartments
    assets.value = loadedAssets
    isAuthenticated.value = true
  } catch (error) {
    const message = error instanceof Error ? error.message : 'Servidor indisponivel.'
    appError.value = message.startsWith('Sessao') ? '' : message
    isAuthenticated.value = false
  } finally {
    isLoadingData.value = false
  }
}

async function submitLogin() {
  isLoggingIn.value = true
  appError.value = ''
  try {
    await login(loginPassword.value)
    isAuthenticated.value = true
    loginPassword.value = ''
    await loadData()
  } catch (error) {
    appError.value = error instanceof Error ? error.message : 'Nao foi possivel entrar.'
  } finally {
    isLoggingIn.value = false
  }
}

function openNewAssetModal() {
  formError.value = ''
  editingAsset.value = null
  isAssetModalOpen.value = true
}

function openEditAssetModal(asset: AssetItem) {
  formError.value = ''
  editingAsset.value = asset
  isAssetModalOpen.value = true
}

function closeAssetModal() {
  isAssetModalOpen.value = false
  editingAsset.value = null
}

async function saveAsset(asset: AssetFormData) {
  isSaving.value = true
  formError.value = ''
  try {
    if (editingAsset.value) {
      const savedAsset = await apiUpdateAsset(editingAsset.value.id, asset)
      assets.value = assets.value.map((currentAsset) =>
        currentAsset.id === savedAsset.id ? savedAsset : currentAsset,
      )
    } else {
      const savedAsset = await apiCreateAsset(asset)
      assets.value = [savedAsset, ...assets.value]
    }
    closeAssetModal()
  } catch (error) {
    formError.value = error instanceof Error ? error.message : 'Nao foi possivel salvar o bem.'
  } finally {
    isSaving.value = false
  }
}

async function deleteAsset(assetId: string) {
  isSaving.value = true
  formError.value = ''
  try {
    await apiDeleteAsset(assetId)
    assets.value = assets.value.filter((asset) => asset.id !== assetId)
    assetPendingDeletion.value = null
  } catch (error) {
    formError.value = error instanceof Error ? error.message : 'Nao foi possivel excluir o bem.'
  } finally {
    isSaving.value = false
  }
}

function requestDeleteAsset(asset: AssetItem) {
  assetPendingDeletion.value = asset
}

function confirmDeleteAsset() {
  if (!assetPendingDeletion.value) return
  deleteAsset(assetPendingDeletion.value.id)
}

function openNewDepartmentModal() {
  formError.value = ''
  editingDepartment.value = null
  isDepartmentModalOpen.value = true
}

function openEditDepartmentModal(department: DepartmentItem) {
  formError.value = ''
  editingDepartment.value = department
  isDepartmentModalOpen.value = true
}

function closeDepartmentModal() {
  isDepartmentModalOpen.value = false
  editingDepartment.value = null
}

async function saveDepartment(department: DepartmentFormData) {
  isSaving.value = true
  formError.value = ''
  try {
    if (editingDepartment.value) {
      const savedDepartment = await apiUpdateDepartment(editingDepartment.value.id, department)
      departments.value = departments.value.map((currentDepartment) =>
        currentDepartment.id === savedDepartment.id ? savedDepartment : currentDepartment,
      )
      assets.value = assets.value.map((asset) =>
        asset.department_id === savedDepartment.id
          ? { ...asset, setor: savedDepartment.nome }
          : asset,
      )
    } else {
      const savedDepartment = await apiCreateDepartment(department)
      departments.value = [savedDepartment, ...departments.value]
    }
    closeDepartmentModal()
  } catch (error) {
    formError.value = error instanceof Error ? error.message : 'Nao foi possivel salvar o setor.'
  } finally {
    isSaving.value = false
  }
}

async function deleteDepartment(departmentId: string) {
  isSaving.value = true
  formError.value = ''
  try {
    await apiDeleteDepartment(departmentId)
    departments.value = departments.value.filter((department) => department.id !== departmentId)
    departmentPendingDeletion.value = null
  } catch (error) {
    formError.value = error instanceof Error ? error.message : 'Nao foi possivel excluir o setor.'
  } finally {
    isSaving.value = false
  }
}

function requestDeleteDepartment(department: DepartmentItem) {
  departmentPendingDeletion.value = department
}

function confirmDeleteDepartment() {
  if (!departmentPendingDeletion.value) return
  deleteDepartment(departmentPendingDeletion.value.id)
}

const stats = computed(() => [
  {
    label: 'Total de Bens',
    value: `${assets.value.length}`,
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
])

const navItems = [
  { label: 'Dashboard', href: '#dashboard', icon: 'dashboard' },
  { label: 'Bens', href: '#bens', icon: 'inventory_2' },
  { label: 'Movimentações', href: '#movimentacoes', icon: 'sync_alt' },
  { label: 'Inventário', href: '#inventario', icon: 'assignment' },
  { label: 'Setores', href: '#setores', icon: 'account_tree' },
  { label: 'Usuários', href: '#usuarios', icon: 'group' },
  { label: 'Configurações', href: '#configuracoes', icon: 'settings' },
]

onMounted(() => {
  void loadData()
})
</script>

<template>
  <div v-if="!isAuthenticated" class="login-shell">
    <form class="login-panel" aria-label="Login administrativo" @submit.prevent="submitLogin">
      <div class="brand login-brand">
        <strong>PatriSapiranga</strong>
        <span>Controle Patrimonial</span>
      </div>

      <div>
        <h1>Acesso administrativo</h1>
        <p>Entre para carregar e salvar os dados no servidor.</p>
      </div>

      <label>
        <span>Senha</span>
        <input
          v-model="loginPassword"
          type="password"
          autocomplete="current-password"
          required
          :disabled="isLoggingIn"
        />
      </label>

      <p v-if="appError" class="error-message" role="alert">{{ appError }}</p>

      <button class="primary-button" type="submit" :disabled="isLoggingIn">
        <span class="material-symbols-rounded button-icon" aria-hidden="true">login</span>
        {{ isLoggingIn ? 'Entrando...' : 'Entrar' }}
      </button>
    </form>
  </div>

  <div v-else class="app-shell">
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
          :aria-current="item.label === activePage ? 'page' : undefined"
          @click.prevent="activePage = item.label"
        >
          <span class="material-symbols-rounded nav-icon" aria-hidden="true">{{ item.icon }}</span>
          <span>{{ item.label }}</span>
        </a>
      </nav>
    </aside>

    <main class="main-panel">
      <p v-if="appError" class="status-banner" role="alert">{{ appError }}</p>

      <template v-if="activePage === 'Dashboard'">
        <header class="page-header">
          <div class="page-title">
            <h1>Dashboard</h1>
            <p>Visão geral do patrimônio</p>
          </div>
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
      </template>

      <template v-else-if="activePage === 'Bens'">
        <header class="page-header">
          <div class="page-title">
            <h1>Bens Patrimoniais</h1>
            <p>{{ assets.length }} bens cadastrados</p>
          </div>

          <div class="page-actions" aria-label="Ações de bens">
            <button class="secondary-button" type="button">
              <span class="material-symbols-rounded button-icon" aria-hidden="true"
                >upload_file</span
              >
              Importar
            </button>
            <button
              class="primary-button"
              type="button"
              :disabled="isLoadingData"
              @click="openNewAssetModal"
            >
              <span class="material-symbols-rounded button-icon" aria-hidden="true">add</span>
              Novo Bem
            </button>
          </div>
        </header>

        <section class="assets-panel" aria-label="Lista de bens patrimoniais">
          <p v-if="isLoadingData" class="loading-state">Carregando bens e setores...</p>

          <label class="search-field">
            <span class="material-symbols-rounded search-icon" aria-hidden="true">search</span>
            <input
              v-model="assetSearch"
              type="search"
              placeholder="Buscar por patrimônio, descrição, setor ou estado"
            />
          </label>

          <div v-if="visibleAssets.length === 0" class="empty-state">
            <span class="material-symbols-rounded empty-state-icon" aria-hidden="true">
              inventory_2
            </span>
            <div>
              <h2>{{ assetSearch ? 'Nenhum bem encontrado' : 'Nenhum bem cadastrado' }}</h2>
              <p>
                {{
                  assetSearch
                    ? 'Revise o termo da busca ou limpe o campo para ver todos os bens.'
                    : 'Cadastre o primeiro bem patrimonial para começar o inventário local.'
                }}
              </p>
            </div>
          </div>

          <template v-else>
            <AssetCard
              v-for="asset in visibleAssets"
              :key="asset.id"
              :asset="asset"
              @edit="openEditAssetModal"
              @delete="requestDeleteAsset"
            />
          </template>
        </section>

        <div
          v-if="isAssetModalOpen"
          class="modal-backdrop"
          role="presentation"
          @click.self="closeAssetModal"
        >
          <section
            class="asset-modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="asset-modal-title"
          >
            <header class="asset-modal-header">
              <div>
                <h2 id="asset-modal-title">{{ editingAsset ? 'Editar Bem' : 'Novo Bem' }}</h2>
                <p>
                  {{
                    editingAsset
                      ? 'Atualize o bem patrimonial salvo localmente.'
                      : 'Cadastre um bem patrimonial localmente.'
                  }}
                </p>
              </div>

              <button
                class="icon-button"
                type="button"
                aria-label="Fechar modal"
                @click="closeAssetModal"
              >
                <span class="material-symbols-rounded" aria-hidden="true">close</span>
              </button>
            </header>

            <AssetForm
              :initial-value="editingAsset"
              :departments="departments"
              :submit-label="editingAsset ? 'Salvar Alterações' : 'Salvar Bem'"
              :disabled="isSaving"
              @submit="saveAsset"
            />

            <p v-if="formError" class="error-message" role="alert">{{ formError }}</p>
          </section>
        </div>

        <div
          v-if="assetPendingDeletion"
          class="modal-backdrop"
          role="presentation"
          @click.self="assetPendingDeletion = null"
        >
          <section
            class="confirm-modal"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="delete-modal-title"
            aria-describedby="delete-modal-description"
          >
            <header class="asset-modal-header">
              <div>
                <h2 id="delete-modal-title">Excluir Bem</h2>
                <p id="delete-modal-description">
                  Confirme para excluir {{ assetPendingDeletion.nome }}.
                </p>
              </div>
            </header>

            <div class="confirm-actions">
              <p v-if="formError" class="error-message" role="alert">{{ formError }}</p>
              <button
                class="secondary-button"
                type="button"
                :disabled="isSaving"
                @click="assetPendingDeletion = null"
              >
                Cancelar
              </button>
              <button
                class="danger-button"
                type="button"
                :disabled="isSaving"
                @click="confirmDeleteAsset"
              >
                {{ isSaving ? 'Excluindo...' : 'Excluir' }}
              </button>
            </div>
          </section>
        </div>
      </template>

      <template v-else-if="activePage === 'Setores'">
        <header class="page-header">
          <div class="page-title">
            <h1>Setores</h1>
            <p>{{ departments.length }} setores cadastrados</p>
          </div>

          <div class="page-actions" aria-label="Ações de setores">
            <button
              class="primary-button"
              type="button"
              :disabled="isLoadingData"
              @click="openNewDepartmentModal"
            >
              <span class="material-symbols-rounded button-icon" aria-hidden="true">add</span>
              Novo Setor
            </button>
          </div>
        </header>

        <section class="assets-panel" aria-label="Lista de setores">
          <p v-if="isLoadingData" class="loading-state">Carregando setores...</p>

          <label class="search-field">
            <span class="material-symbols-rounded search-icon" aria-hidden="true">search</span>
            <input
              v-model="departmentSearch"
              type="search"
              placeholder="Buscar por setor, código ou responsável"
            />
          </label>

          <div v-if="visibleDepartments.length === 0" class="empty-state">
            <span class="material-symbols-rounded empty-state-icon" aria-hidden="true">
              account_tree
            </span>
            <div>
              <h2>
                {{ departmentSearch ? 'Nenhum setor encontrado' : 'Nenhum setor cadastrado' }}
              </h2>
              <p>
                {{
                  departmentSearch
                    ? 'Revise o termo da busca ou limpe o campo para ver todos os setores.'
                    : 'Cadastre setores para organizar os bens por área responsável.'
                }}
              </p>
            </div>
          </div>

          <template v-else>
            <DepartmentCard
              v-for="department in visibleDepartments"
              :key="department.id"
              :department="department"
              @edit="openEditDepartmentModal"
              @delete="requestDeleteDepartment"
            />
          </template>
        </section>

        <div
          v-if="isDepartmentModalOpen"
          class="modal-backdrop"
          role="presentation"
          @click.self="closeDepartmentModal"
        >
          <section
            class="asset-modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="department-modal-title"
          >
            <header class="asset-modal-header">
              <div>
                <h2 id="department-modal-title">
                  {{ editingDepartment ? 'Editar Setor' : 'Novo Setor' }}
                </h2>
                <p>
                  {{
                    editingDepartment
                      ? 'Atualize o setor salvo localmente.'
                      : 'Cadastre um setor localmente.'
                  }}
                </p>
              </div>

              <button
                class="icon-button"
                type="button"
                aria-label="Fechar modal"
                @click="closeDepartmentModal"
              >
                <span class="material-symbols-rounded" aria-hidden="true">close</span>
              </button>
            </header>

            <DepartmentForm
              :initial-value="editingDepartment"
              :submit-label="editingDepartment ? 'Salvar Alterações' : 'Salvar Setor'"
              :disabled="isSaving"
              @submit="saveDepartment"
            />

            <p v-if="formError" class="error-message" role="alert">{{ formError }}</p>
          </section>
        </div>

        <div
          v-if="departmentPendingDeletion"
          class="modal-backdrop"
          role="presentation"
          @click.self="departmentPendingDeletion = null"
        >
          <section
            class="confirm-modal"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="delete-department-title"
            aria-describedby="delete-department-description"
          >
            <header class="asset-modal-header">
              <div>
                <h2 id="delete-department-title">Excluir Setor</h2>
                <p id="delete-department-description">
                  Confirme para excluir {{ departmentPendingDeletion.nome }}.
                </p>
              </div>
            </header>

            <div class="confirm-actions">
              <p v-if="formError" class="error-message" role="alert">{{ formError }}</p>
              <button
                class="secondary-button"
                type="button"
                :disabled="isSaving"
                @click="departmentPendingDeletion = null"
              >
                Cancelar
              </button>
              <button
                class="danger-button"
                type="button"
                :disabled="isSaving"
                @click="confirmDeleteDepartment"
              >
                {{ isSaving ? 'Excluindo...' : 'Excluir' }}
              </button>
            </div>
          </section>
        </div>
      </template>

      <template v-else>
        <header class="page-header">
          <div class="page-title">
            <h1>{{ activePage }}</h1>
            <p>Área prevista para a próxima etapa do controle patrimonial.</p>
          </div>
        </header>

        <section class="placeholder-panel" aria-label="Seção em construção">
          <span class="material-symbols-rounded placeholder-icon" aria-hidden="true">
            construction
          </span>
          <div>
            <h2>Fluxo ainda não implementado</h2>
            <p>
              A navegação já reserva esta área, mas as ações principais continuam em Bens e Setores.
            </p>
          </div>
        </section>
      </template>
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

.login-shell {
  display: grid;
  min-height: 100vh;
  place-items: center;
  background: #0b0b0b;
  padding: 20px;
}

.login-panel {
  display: grid;
  width: min(420px, 100%);
  gap: 18px;
  border: 1px solid #343434;
  border-radius: 8px;
  background: #191919;
  padding: 22px;
}

.login-brand {
  min-height: auto;
  border-bottom: 0;
  padding: 0;
}

.login-panel h1 {
  margin: 0 0 5px;
  font-size: 24px;
  line-height: 1.25;
}

.login-panel p {
  margin: 0;
  color: #c7c3bd;
  font-size: 14px;
  line-height: 1.5;
}

.login-panel label {
  display: grid;
  gap: 6px;
}

.login-panel label span {
  color: #c7c3bd;
  font-size: 12px;
}

.login-panel input {
  min-height: 40px;
  width: 100%;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #242424;
  color: #f3f3f3;
  font: inherit;
  padding: 0 10px;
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
  border-radius: 6px;
  margin: 0 8px;
  padding: 0 14px;
  color: #c7c3bd;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
  outline: 0;
}

.nav-link:hover {
  color: #f2f2f2;
  background: #202020;
}

.nav-link:focus-visible,
.primary-button:focus-visible,
.secondary-button:focus-visible,
.danger-button:focus-visible,
.icon-button:focus-visible,
.search-field:focus-within {
  outline: 2px solid #d9a328;
  outline-offset: 2px;
}

.nav-link[aria-current='page'] {
  color: #f3f3f3;
  background: #222222;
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
  display: flex;
  min-height: 100px;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  border-bottom: 1px solid #343434;
  background: #191919;
  padding: 24px;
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

.page-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.primary-button,
.secondary-button {
  display: inline-flex;
  min-height: 41px;
  align-items: center;
  justify-content: center;
  gap: 9px;
  border-radius: 6px;
  padding: 0 15px;
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

.primary-button:disabled,
.secondary-button:disabled,
.danger-button:disabled,
.icon-button:disabled,
.login-panel input:disabled {
  cursor: not-allowed;
  opacity: 0.62;
}

.primary-button {
  border: 1px solid #d9a328;
  background: #d9a328;
  color: #18120a;
}

.secondary-button {
  border: 1px solid #3f3f3f;
  background: #191919;
  color: #f0f0f0;
}

.button-icon {
  color: inherit;
  font-size: 19px;
}

.status-banner,
.error-message,
.loading-state {
  margin: 0;
  border: 1px solid #4b211f;
  border-radius: 6px;
  background: #211312;
  color: #f0b1ab;
  font-size: 14px;
  line-height: 1.45;
  padding: 10px 12px;
}

.status-banner {
  margin: 16px 24px 0;
}

.loading-state {
  border-color: #3f3f3f;
  background: #191919;
  color: #c7c3bd;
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
  color: #e06f68;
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

.assets-panel {
  display: grid;
  gap: 8px;
  padding: 24px;
}

.search-field {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 42px;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #242424;
  padding: 0 12px;
  margin-bottom: 17px;
}

.search-icon {
  color: #d7d7d7;
  font-size: 22px;
}

.search-field input {
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: #f3f3f3;
  font: inherit;
  font-size: 16px;
}

.search-field input::placeholder {
  color: #a7a7ad;
}

.empty-state,
.placeholder-panel {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  border: 1px solid #343434;
  border-radius: 8px;
  background: #141414;
  padding: 18px;
}

.empty-state-icon,
.placeholder-icon {
  width: 38px;
  height: 38px;
  border: 1px solid #3f3f3f;
  border-radius: 8px;
  background: #202020;
  color: #d9a328;
  font-size: 22px;
}

.empty-state h2,
.placeholder-panel h2 {
  margin: 0 0 5px;
  color: #f0f0f0;
  font-size: 15px;
  line-height: 1.35;
}

.empty-state p,
.placeholder-panel p {
  max-width: 62ch;
  margin: 0;
  color: #c7c3bd;
  font-size: 14px;
  line-height: 1.5;
}

.placeholder-panel {
  margin: 24px;
}

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: grid;
  align-items: center;
  justify-items: center;
  background: rgb(0 0 0 / 68%);
  padding: 20px;
  overflow-y: auto;
}

.asset-modal {
  width: min(640px, 100%);
  max-height: calc(100vh - 40px);
  overflow-y: auto;
  border: 1px solid #3f3f3f;
  border-radius: 8px;
  background: #191919;
  box-shadow: 0 24px 80px rgb(0 0 0 / 55%);
  padding: 18px;
}

.confirm-modal {
  width: min(420px, 100%);
  border: 1px solid #3f3f3f;
  border-radius: 8px;
  background: #191919;
  box-shadow: 0 24px 80px rgb(0 0 0 / 55%);
  padding: 18px;
}

.asset-modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
}

.asset-modal-header h2 {
  margin: 0 0 4px;
  color: #f0f0f0;
  font-size: 20px;
  line-height: 1.25;
}

.asset-modal-header p {
  margin: 0;
  color: #c7c3bd;
  font-size: 14px;
}

.icon-button {
  display: inline-flex;
  width: 36px;
  height: 36px;
  align-items: center;
  justify-content: center;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #242424;
  color: #f0f0f0;
  cursor: pointer;
}

.confirm-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, auto));
  justify-content: flex-end;
  gap: 10px;
}

.confirm-actions .error-message {
  grid-column: 1 / -1;
}

.danger-button {
  display: inline-flex;
  min-height: 41px;
  align-items: center;
  justify-content: center;
  border: 1px solid #8f2421;
  border-radius: 6px;
  background: #8f2421;
  color: #ffffff;
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  padding: 0 15px;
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
    display: flex;
    gap: 4px;
    overflow-x: auto;
    border-bottom: 1px solid #343434;
    padding: 8px;
    scrollbar-width: thin;
  }

  .nav-link {
    flex: 0 0 auto;
    margin: 0;
    white-space: nowrap;
  }

  .page-header {
    min-height: auto;
    flex-direction: column;
  }

  .assets-panel {
    padding: 16px;
  }

  .placeholder-panel {
    margin: 16px;
  }

  .stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: 16px;
  }

  .page-actions {
    width: 100%;
  }

  .primary-button,
  .secondary-button,
  .danger-button {
    flex: 1 1 145px;
  }

  .confirm-actions {
    grid-template-columns: 1fr;
    flex-direction: column-reverse;
  }
}

@media (max-width: 520px) {
  .stats-grid {
    grid-template-columns: 1fr;
  }

  .page-header {
    padding: 18px 16px;
  }

  .empty-state,
  .placeholder-panel {
    flex-direction: column;
  }
}
</style>
