<script setup lang="ts">
import { onWatcherCleanup, ref, useTemplateRef, watch } from 'vue';
import { isAbortError, timeout } from '@/fetch/abort';
import { isAdmin } from '@/fetch/auth';
import type { ICard } from '@/cards/types';
import type { ICardTransaction, IContainerTransfers } from './types';
import { updateDescription, loadSavedSearch } from './fetches';

interface ITransactionProps {
  log: ICardTransaction;
  transfers: IContainerTransfers[];
  search: string;
}
interface ITransactionEmits {
  search: [search: string];
  select: [card: Pick<ICard, 'scryfallId' | 'name'>];
}

const { log, transfers, search: routeSearch } = defineProps<ITransactionProps>();
const emits = defineEmits<ITransactionEmits>();
const panels = useTemplateRef('panels');
const isLoading = ref(false);
const isDirty = ref(false);
const description = ref(log.description ?? '');
const search = ref<string | null>(loadSavedSearch() || routeSearch);
const openPanels = ref<IContainerTransfers['containerId'][]>([]);
const containersById = new Map(transfers.map((ct) => [ct.containerId, ct.containerName]));
const normalize = (value: string | null) => (value ?? '').trim().toLowerCase();

const isMatch = (name: string) => {
  const term = normalize(search.value);
  return !!term && name.toLowerCase().includes(term);
};

const handleSave = async () => {
  isDirty.value = false;
  isLoading.value = true;
  try {
    await updateDescription(log.groupId, description.value);
  } finally {
    isLoading.value = false;
  }
};

const handleSelect = (event: MouseEvent, card: Pick<ICard, 'scryfallId' | 'name'>) => {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) {
    return;
  }
  event.preventDefault();
  emits('select', card);
};

watch(description, () => {
  isDirty.value = true;
});

watch(
  search,
  async (value, prev) => {
    const abortController = new AbortController();
    onWatcherCleanup(() => abortController.abort());

    const term = normalize(value);
    openPanels.value = term
      ? transfers
          .filter((transfer) => transfer.cards.some((card) => isMatch(card.name)))
          .map((transfer) => transfer.containerId)
      : [];

    try {
      if (prev !== undefined) {
        await timeout(150, abortController.signal);
        emits('search', (value ?? '').trim());
      }
      if (!term) return;

      await timeout(250, abortController.signal);
      panels.value?.$el
        .querySelector('.match-row')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    } catch (e) {
      if (!isAbortError(e)) throw e;
    }
  },
  { immediate: true },
);
</script>

<template>
  <div class="transaction-header">
    <h2 class="text-h5">{{ new Date(log.time).toLocaleString() }}</h2>
    <h3>Amount: {{ log.total }}</h3>
  </div>
  <v-textarea
    v-model="description"
    :loading="isLoading"
    :readonly="!isAdmin"
    label="Description"
    variant="outlined"
    auto-grow
    rows="1"
  >
    <template v-if="isAdmin" #append-inner>
      <v-btn icon="$complete" variant="plain" :disabled="!isDirty" @click="handleSave" />
    </template>
  </v-textarea>
  <v-text-field
    v-model="search"
    label="Search cards in this transaction..."
    prepend-inner-icon="mdi-magnify"
    variant="outlined"
    clearable
  />
  <v-expansion-panels
    v-if="transfers && transfers.length > 0"
    ref="panels"
    v-model="openPanels"
    multiple
  >
    <v-expansion-panel
      v-for="transfer in transfers"
      :key="transfer.containerId"
      :value="transfer.containerId"
    >
      <v-expansion-panel-title>
        <div class="parent-panel-title">
          <v-card-subtitle class="panel-title">{{ transfer.containerName }}</v-card-subtitle>
          <v-card-subtitle>Amount: {{ Math.abs(transfer.total) }}</v-card-subtitle>
        </div>
      </v-expansion-panel-title>
      <v-expansion-panel-text class="log-table">
        <v-table>
          <thead>
            <tr>
              <th class="name-col">Name</th>
              <th>Card</th>
              <th>Action</th>
              <th class="text-right">Amount</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="card in transfer.cards"
              :key="card.scryfallId"
              :class="{ 'match-row': isMatch(card.name) }"
            >
              <td class="name-col" data-label="Name">
                <router-link
                  v-slot="{ href }"
                  :to="{ name: 'card', params: { scryfallId: card.scryfallId } }"
                  custom
                >
                  <a :href @click="handleSelect($event, card)">{{ card.name }}</a>
                </router-link>
              </td>
              <td data-label="Card">
                <v-img
                  inline
                  class="card-img"
                  :alt="card.name"
                  :lazy-src="card.imageUrls.preview"
                  :src="card.imageUrls.normal"
                />
              </td>
              <td data-label="Action">
                <router-link
                  v-if="card.withContainerId"
                  :to="{
                    name: 'container',
                    params: { containerId: card.withContainerId },
                    query: { search: card.name },
                  }"
                >
                  {{ card.delta > 0 ? 'From' : 'To' }}
                  {{ containersById.get(card.withContainerId) }}
                </router-link>
                <router-link
                  v-else-if="card.delta > 0"
                  :to="{
                    name: 'container',
                    params: { containerId: transfer.containerId },
                    query: { search: card.name },
                  }"
                >
                  <i>Added</i>
                </router-link>
                <i v-else>Removed</i>
              </td>
              <td class="text-right" data-label="Amount">{{ Math.abs(card.delta) }}</td>
            </tr>
          </tbody>
        </v-table>
      </v-expansion-panel-text>
    </v-expansion-panel>
  </v-expansion-panels>
</template>

<style lang="css" scoped>
.match-row {
  background-color: rgba(var(--v-theme-primary), 0.12);
  scroll-margin-top: 80px;
}

.transaction-header {
  padding: 0 8px 16px;
  display: flex;
  flex-direction: row;
  align-items: last baseline;
  justify-content: space-between;
}

.name-col {
  width: 300px;
}

.panel-title {
  color: var(--color-primary);
  padding-bottom: 8px;
  font-size: 1.25rem;
}

.parent-panel-title {
  display: flex;
  flex-direction: column;
  justify-content: left;
  align-items: left;
  width: 100%;
}

.card-img {
  min-height: var(--card-height-sm);
  min-width: var(--card-width-sm);
  border-radius: var(--card-corners-sm);
}

@media (max-width: 600px) {
  .log-table :deep(thead) {
    display: none;
  }

  .log-table :deep(table),
  .log-table :deep(tbody),
  .log-table :deep(tr),
  .log-table :deep(td) {
    display: block;
    width: 100%;
  }

  .log-table :deep(tr) {
    margin-bottom: 12px;
    border-bottom: 2px solid rgba(0, 0, 0, 0.12);
    padding-bottom: 8px;
  }

  .log-table :deep(td) {
    display: flex;
    justify-content: space-between;
    align-items: center;
    text-align: right;
    padding: 4px 8px;
  }

  .log-table :deep(td)::before {
    content: attr(data-label);
    font-weight: bold;
    text-align: left;
    margin-right: 8px;
  }

  .log-table :deep(.name-col) {
    width: 100%;
  }

  .log-table :deep(td[data-label='Action']),
  .log-table :deep(td[data-label='Amount']) {
    justify-content: right;
    gap: 8px;
  }

  .log-table :deep(td[data-label='Card']) {
    flex-direction: column;
    align-items: flex-start;
    position: relative;
  }
}
</style>
