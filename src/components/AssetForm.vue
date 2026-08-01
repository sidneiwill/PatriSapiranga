<script setup lang="ts">
import { reactive, watch } from 'vue'

interface AssetFormData {
  patrimonio: string
  nome: string
  department_id: string
  estado: string
}

interface DepartmentOption {
  id: string
  nome: string
}

const emit = defineEmits<{
  submit: [asset: AssetFormData]
}>()

const props = withDefaults(
  defineProps<{
    initialValue?: AssetFormData | null
    submitLabel?: string
    departments?: DepartmentOption[]
    disabled?: boolean
  }>(),
  {
    initialValue: null,
    submitLabel: 'Salvar Bem',
    departments: () => [],
    disabled: false,
  },
)

const form = reactive<AssetFormData>({
  patrimonio: props.initialValue?.patrimonio ?? '',
  nome: props.initialValue?.nome ?? '',
  department_id: props.initialValue?.department_id ?? '',
  estado: props.initialValue?.estado ?? 'Bom',
})

watch(
  () => props.initialValue,
  (asset) => {
    form.patrimonio = asset?.patrimonio ?? ''
    form.nome = asset?.nome ?? ''
    form.department_id = asset?.department_id ?? ''
    form.estado = asset?.estado ?? 'Bom'
  },
)

function submitForm() {
  emit('submit', {
    patrimonio: form.patrimonio.trim(),
    nome: form.nome.trim(),
    department_id: form.department_id.trim(),
    estado: form.estado,
  })

  form.patrimonio = ''
  form.nome = ''
  form.department_id = ''
  form.estado = 'Bom'
}
</script>

<template>
  <form class="asset-form" aria-label="Adicionar bem patrimonial" @submit.prevent="submitForm">
    <label>
      <span>Patrimônio</span>
      <input v-model="form.patrimonio" name="patrimonio" required :disabled="props.disabled" />
    </label>

    <label>
      <span>Descrição</span>
      <input v-model="form.nome" name="nome" required :disabled="props.disabled" />
    </label>

    <label>
      <span>Setor</span>
      <select v-model="form.department_id" name="department_id" required :disabled="props.disabled">
        <option value="" disabled>Selecione um setor</option>
        <option v-for="department in props.departments" :key="department.id" :value="department.id">
          {{ department.nome }}
        </option>
      </select>
    </label>

    <label>
      <span>Estado</span>
      <select v-model="form.estado" name="estado" :disabled="props.disabled">
        <option>Bom</option>
        <option>Regular</option>
        <option>Ruim</option>
      </select>
    </label>

    <button class="primary-button asset-form-submit" type="submit" :disabled="props.disabled">
      <span class="material-symbols-rounded button-icon" aria-hidden="true">add</span>
      {{ props.disabled ? 'Salvando...' : submitLabel }}
    </button>
  </form>
</template>

<style scoped>
.asset-form {
  display: grid;
  grid-template-columns:
    minmax(0, 1fr)
    minmax(0, 1fr);
  gap: 12px;
  align-items: end;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #191919;
  padding: 16px;
}

.asset-form label {
  display: grid;
  gap: 6px;
}

.asset-form span {
  color: #c7c3bd;
  font-size: 12px;
}

.asset-form input,
.asset-form select {
  min-height: 38px;
  width: 100%;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #242424;
  color: #f3f3f3;
  font: inherit;
  padding: 0 10px;
}

.primary-button {
  display: inline-flex;
  min-height: 41px;
  align-items: center;
  justify-content: center;
  gap: 9px;
  border: 1px solid #d9a328;
  border-radius: 6px;
  background: #d9a328;
  color: #18120a;
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  padding: 0 15px;
}

.primary-button:focus-visible,
.asset-form input:focus-visible,
.asset-form select:focus-visible {
  outline: 2px solid #d9a328;
  outline-offset: 2px;
}

.button-icon {
  color: inherit;
  font-size: 19px;
}

.asset-form-submit {
  grid-column: 1 / -1;
  min-width: 128px;
  width: 100%;
}

@media (max-width: 620px) {
  .asset-form {
    grid-template-columns: 1fr;
  }
}
</style>
