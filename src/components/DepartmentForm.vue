<script setup lang="ts">
import { reactive, watch } from 'vue'

interface DepartmentFormData {
  nome: string
  codigo: string
  responsavel: string
}

const emit = defineEmits<{
  submit: [department: DepartmentFormData]
}>()

const props = withDefaults(
  defineProps<{
    initialValue?: DepartmentFormData | null
    submitLabel?: string
    disabled?: boolean
  }>(),
  {
    initialValue: null,
    submitLabel: 'Salvar Setor',
    disabled: false,
  },
)

const form = reactive<DepartmentFormData>({
  nome: props.initialValue?.nome ?? '',
  codigo: props.initialValue?.codigo ?? '',
  responsavel: props.initialValue?.responsavel ?? '',
})

watch(
  () => props.initialValue,
  (department) => {
    form.nome = department?.nome ?? ''
    form.codigo = department?.codigo ?? ''
    form.responsavel = department?.responsavel ?? ''
  },
)

function submitForm() {
  emit('submit', {
    nome: form.nome.trim(),
    codigo: form.codigo.trim(),
    responsavel: form.responsavel.trim(),
  })

  form.nome = ''
  form.codigo = ''
  form.responsavel = ''
}
</script>

<template>
  <form class="department-form" aria-label="Adicionar setor" @submit.prevent="submitForm">
    <label>
      <span>Nome</span>
      <input v-model="form.nome" name="nome" required :disabled="props.disabled" />
    </label>

    <label>
      <span>Código</span>
      <input v-model="form.codigo" name="codigo" required :disabled="props.disabled" />
    </label>

    <label>
      <span>Responsável</span>
      <input v-model="form.responsavel" name="responsavel" required :disabled="props.disabled" />
    </label>

    <button class="primary-button department-form-submit" type="submit" :disabled="props.disabled">
      <span class="material-symbols-rounded button-icon" aria-hidden="true">add</span>
      {{ props.disabled ? 'Salvando...' : submitLabel }}
    </button>
  </form>
</template>

<style scoped>
.department-form {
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

.department-form label {
  display: grid;
  gap: 6px;
}

.department-form span {
  color: #c7c3bd;
  font-size: 12px;
}

.department-form input {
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
.department-form input:focus-visible {
  outline: 2px solid #d9a328;
  outline-offset: 2px;
}

.button-icon {
  color: inherit;
  font-size: 19px;
}

.department-form-submit {
  grid-column: 1 / -1;
  width: 100%;
}

@media (max-width: 620px) {
  .department-form {
    grid-template-columns: 1fr;
  }
}
</style>
