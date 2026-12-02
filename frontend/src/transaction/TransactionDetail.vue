<script setup lang="ts">
import { computed, onUnmounted, onWatcherCleanup, ref, useTemplateRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import fetchApi from '@/fetch/api';
import type { ICardTransaction, IContainerTransfers } from './types';
import { isAdmin } from '@/fetch/auth';

interface ITransactionProps {
  log: ICardTransaction;
  transfers: IContainerTransfers[];
}
const STORAGE_KEY = 'transactionSearch';
function loadSavedSearch(): string {
  try {
    return sessionStorage.getItem(STORAGE_KEY) ?? '';
  } catch {
    return '';
  }
}

function saveSearch(term: string) {
  try {
    if (term) sessionStorage.setItem(STORAGE_KEY, term);
    else sessionStorage.removeItem(STORAGE_KEY);
  } catch {
    // storage unavailable, the URL still carries the term
  }
}
const normalize = (value: string | null | undefined) => (value ?? '').trim().toLowerCase();
const route = useRoute();
const router = useRouter();
const { log, transfers } = defineProps<ITransactionProps>();
const routeSearch = computed(() =>
  typeof route.query.search === 'string' ? route.query.search : '',
);
const search = ref<string | null>(routeSearch.value || loadSavedSearch());
const openPanels = ref<IContainerTransfers['containerId'][]>([]);
const panelsRef = useTemplateRef<{ $el: HTMLElement }>('panelsRef');
let scrollTimer: ReturnType<typeof setTimeout> | undefined;
const pageName = route.name;

const loading = ref(false);
const disabled = ref(true);
const description = ref(log.description);

const transactionAt = new Date(log.time);
const containersById = new Map(transfers.map((ct) => [ct.containerId, ct.containerName]));

function isMatch(name: string) {
  const term = normalize(search.value);
  return !!term && name.toLowerCase().includes(term);
}

watch(description, () => {
  disabled.value = false;
});

function syncUrl() {
  if (route.name !== pageName) return; // already navigated away, don't touch another page's URL
  const term = (search.value ?? '').trim() || undefined;
  if ((term ?? '') !== routeSearch.value) {
    router.replace({ query: { ...route.query, search: term } });
  }
}

async function openCard(
  event: MouseEvent,
  card: { name: string; scryfallId: string },
  navigate: () => Promise<unknown>,
) {
  // let the browser handle ctrl/cmd/shift/middle clicks (new tab or window)
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) {
    return;
  }
  event.preventDefault();

  search.value = card.name;
  // store the term on this history entry first, so Back restores it
  await router.replace({ query: { ...route.query, search: card.name } });
  await navigate();
}

watch(
  search,
  (value, previous) => {
    saveSearch((value ?? '').trim());
    const timer = setTimeout(syncUrl, 150);
    onWatcherCleanup(() => clearTimeout(timer));

    const term = normalize(value);
    if (previous !== undefined && term === normalize(previous)) return;

    openPanels.value = term
      ? transfers
          .filter((transfer) => transfer.cards.some((card) => isMatch(card.name)))
          .map((transfer) => transfer.containerId)
      : [];

    clearTimeout(scrollTimer);
    if (!term) return;

    scrollTimer = setTimeout(() => {
      panelsRef.value?.$el
        .querySelector<HTMLElement>('.match-row')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }, 400);
  },
  { immediate: true },
);
onUnmounted(() => clearTimeout(scrollTimer));
const handleCheck = async () => {
  disabled.value = true;
  loading.value = true;
  try {
    await fetchApi(`/logs/${log.groupId}/description`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ description: description.value }),
    });
  } finally {
    loading.value = false;
  }
};
</script>

<template>
  <div class="transaction-header">
    <h2 class="text-h5">{{ transactionAt.toLocaleString() }}</h2>
    <h3>Amount: {{ log.total }}</h3>
  </div>
  <v-textarea
    v-model="description"
    :loading
    :readonly="!isAdmin"
    label="Description"
    variant="outlined"
    auto-grow
    rows="1"
  >
    <template v-if="isAdmin" #append-inner>
      <v-btn icon="$complete" variant="plain" :disabled @click="handleCheck" />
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
    ref="panelsRef"
    v-model="openPanels"
    variant="default"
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
                  v-slot="{ href, navigate }"
                  :to="{ name: 'card', params: { scryfallId: card.scryfallId } }"
                  custom
                >
                  <a :href @click="openCard($event, card, navigate)">{{ card.name }}</a>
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

.log-table :deep(td[data-label='Card']) {
  flex-direction: column;
  align-items: flex-start;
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
