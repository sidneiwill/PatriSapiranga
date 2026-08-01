<script setup lang="ts">
interface DepartmentItem {
  id: string
  nome: string
  codigo: string
  responsavel: string
}

defineProps<{
  department: DepartmentItem
}>()

defineEmits<{
  edit: [department: DepartmentItem]
  delete: [department: DepartmentItem]
}>()
</script>

<template>
  <article class="department-card">
    <div class="department-card-content">
      <p>Setor {{ department.codigo }}</p>
      <h2>{{ department.nome }}</h2>
      <span>Responsável <b aria-hidden="true">•</b> {{ department.responsavel }}</span>
    </div>

    <div class="department-card-actions" aria-label="Ações do setor">
      <button
        class="icon-button"
        type="button"
        :aria-label="`Editar ${department.nome}`"
        @click="$emit('edit', department)"
      >
        <span class="material-symbols-rounded" aria-hidden="true">edit</span>
      </button>
      <button
        class="icon-button icon-button--danger"
        type="button"
        :aria-label="`Excluir ${department.nome}`"
        @click="$emit('delete', department)"
      >
        <span class="material-symbols-rounded" aria-hidden="true">delete</span>
      </button>
    </div>
  </article>
</template>

<style scoped>
.department-card {
  display: flex;
  min-height: 98px;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #191919;
  padding: 15px 16px;
}

.department-card-content {
  min-width: 0;
}

.department-card p {
  margin: 0 0 5px;
  color: #c7c3bd;
  font-size: 12px;
}

.department-card h2 {
  margin: 0 0 8px;
  color: #f0f0f0;
  font-size: 14px;
  line-height: 1.35;
}

.department-card span {
  color: #d8d0c4;
  font-size: 12px;
}

.department-card b {
  padding: 0 8px;
  color: #b7b0a6;
}

.department-card-actions {
  display: flex;
  flex: 0 0 auto;
  gap: 8px;
}

.icon-button {
  display: inline-flex;
  width: 34px;
  height: 34px;
  align-items: center;
  justify-content: center;
  border: 1px solid #3f3f3f;
  border-radius: 6px;
  background: #242424;
  color: #f0f0f0;
  cursor: pointer;
}

.icon-button--danger {
  color: #e06f68;
}

@media (max-width: 620px) {
  .department-card {
    flex-direction: column;
  }
}
</style>
