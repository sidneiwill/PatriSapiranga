<script setup lang="ts">
import type { AssetItem } from '../api'

defineProps<{
  asset: AssetItem
}>()

defineEmits<{
  edit: [asset: AssetItem]
  delete: [asset: AssetItem]
}>()
</script>

<template>
  <article class="asset-card">
    <div class="asset-card-content">
      <p>Patrimônio {{ asset.patrimonio }}</p>
      <h2>{{ asset.nome }}</h2>
      <span>{{ asset.setor }} <b aria-hidden="true">•</b> {{ asset.estado }}</span>
    </div>

    <div class="asset-card-actions" aria-label="Ações do bem">
      <button
        class="icon-button"
        type="button"
        :aria-label="`Editar ${asset.nome}`"
        @click="$emit('edit', asset)"
      >
        <span class="material-symbols-rounded" aria-hidden="true">edit</span>
      </button>
      <button
        class="icon-button icon-button--danger"
        type="button"
        :aria-label="`Excluir ${asset.nome}`"
        @click="$emit('delete', asset)"
      >
        <span class="material-symbols-rounded" aria-hidden="true">delete</span>
      </button>
    </div>
  </article>
</template>

<style scoped>
.asset-card {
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

.asset-card-content {
  min-width: 0;
}

.asset-card p {
  margin: 0 0 5px;
  color: #c7c3bd;
  font-size: 12px;
}

.asset-card h2 {
  margin: 0 0 8px;
  color: #f0f0f0;
  font-size: 14px;
  line-height: 1.35;
}

.asset-card span {
  color: #d8d0c4;
  font-size: 12px;
}

.asset-card b {
  padding: 0 8px;
  color: #b7b0a6;
}

.asset-card-actions {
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
  .asset-card {
    flex-direction: column;
  }
}
</style>
