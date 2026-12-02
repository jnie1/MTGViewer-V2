<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router';
import { loadRouteData, routeData, toQueryString } from '@/fetch/routeData';
import type { ICard } from '@/cards/types';
import type { ICardTransaction, IContainerTransfers } from '@/transaction/types';
import TransactionDetail from '@/transaction/TransactionDetail.vue';
import { saveSearchTerm } from '@/transaction/fetches';

defineOptions({
  async beforeRouteEnter({ params: { groupId }, meta }) {
    const redirect = await loadRouteData(meta, `/logs/${groupId}`, `/logs/${groupId}/cards`);
    if (redirect) return redirect;
  },
});

const {
  params: { groupId },
  query: { search },
  meta,
} = useRoute();

const router = useRouter();
const log = routeData<ICardTransaction>(meta, `/logs/${groupId}`);
const transfers = routeData<IContainerTransfers[]>(meta, `/logs/${groupId}/cards`);

const handleSearch = (search: string) =>
  router.replace({
    name: 'transaction',
    params: { groupId },
    query: search ? { search } : undefined,
  });

const handleSelect = async ({ scryfallId, name }: Pick<ICard, 'scryfallId' | 'name'>) => {
  await handleSearch(name);
  saveSearchTerm(name);
  router.push({ name: 'card', params: { scryfallId } });
};
</script>

<template>
  <main>
    <transaction-detail
      :log
      :transfers
      :search="toQueryString(search)"
      @search="handleSearch"
      @select="handleSelect"
    />
  </main>
</template>
