<script setup lang="ts">
import { useRoute } from 'vue-router';
import { loadRouteData, routeData } from '@/fetch/routeData';
import { capitalize } from '@/utils';
import type { ICard } from '@/cards/types';
import type { ICardContainer } from '@/containers/types';
import type { ICardTransaction } from '@/transaction/types';
import CardImage from '@/cards/CardImage.vue';
import ManaIcons from '@/cards/ManaIcons.vue';
import PrintCartItem from '@/cart/PrintCartItem.vue';
import { saveSearchTerm } from '@/transaction/fetches';

defineOptions({
  async beforeRouteEnter({ params: { scryfallId }, meta }) {
    const redirect = await loadRouteData(
      meta,
      `/cards/${scryfallId}`,
      `/containers/locations/${scryfallId}`,
      `/logs/history/${scryfallId}`,
    );
    if (redirect) return redirect;
  },
});

const {
  params: { scryfallId },
  meta,
} = useRoute();

const card = routeData<ICard>(meta, `/cards/${scryfallId}`);
const locations = routeData<ICardContainer[]>(meta, `/containers/locations/${scryfallId}`);
const history = routeData<ICardTransaction[]>(meta, `/logs/history/${scryfallId}`);
</script>

<template>
  <main class="card-view">
    <div class="card-top">
      <card-image :card highlight />
      <v-card width="300" min-height="100" density="comfortable" :loading="!card">
        <v-card-item>
          <v-card-title>{{ card.name }}</v-card-title>
          <v-card-subtitle v-if="card.manaCost" class="card-panel-cost">
            <mana-icons :cost="card.manaCost" />
          </v-card-subtitle>
        </v-card-item>
        <v-card-text>
          <p>{{ card.type }}</p>
          <p>{{ capitalize(card.rarity) }}</p>
          <p v-if="card.power || card.toughness">{{ card.power }} / {{ card.toughness }}</p>
        </v-card-text>
      </v-card>
    </div>
    <v-container>
      <v-expansion-panels>
        <v-expansion-panel v-for="container in locations" :key="container.containerId">
          <v-expansion-panel-title>
            <div class="parent-panel-title">
              <v-card-subtitle class="panel-title">{{ container.name }}</v-card-subtitle>
              <v-card-subtitle>Amount: {{ container.amount }}</v-card-subtitle>
            </div>
          </v-expansion-panel-title>
          <v-expansion-panel-text>
            <v-row dense>
              <v-col
                v-for="print in container.prints"
                :key="print.scryfallId"
                cols="12"
                md="6"
                lg="3"
              >
                <print-cart-item :container :max="container.amount" :card="{ ...card, ...print }" />
              </v-col>
            </v-row>
          </v-expansion-panel-text>
        </v-expansion-panel>
      </v-expansion-panels>
    </v-container>
    <v-container v-if="history && history.length > 0">
      <h2>History</h2>
      <v-table density="comfortable">
        <thead>
          <tr>
            <th class="time-col">Time</th>
            <th>Description</th>
            <th>Action</th>
            <th>Amount</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="log in history" :key="log.groupId">
            <td class="time-col">
              <router-link
                :to="{ name: 'transaction', params: { groupId: log.groupId, search: card.name } }"
                class="clickable"
                @click="saveSearchTerm(card.name)"
              >
                {{ new Date(log.time).toLocaleString() }}
              </router-link>
            </td>
            <td>{{ log.description }}</td>
            <td>
              <i v-if="log.total < 0">Removed</i>
              <i v-else>Added</i>
            </td>
            <td>{{ Math.abs(log.total) }}</td>
          </tr>
        </tbody>
      </v-table>
    </v-container>
  </main>
</template>

<style lang="css" scoped>
.card-view {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 40px;
  padding: 12px 0;
}

.card-top {
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: center;
  gap: 40px;
}

.card-panel-cost {
  padding-top: 4px;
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
</style>
