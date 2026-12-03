import fetchApi from '@/fetch/api';
import type { ICardTransaction } from './types';

export function updateDescription(groupId: ICardTransaction['groupId'], description: string) {
  return fetchApi(`/logs/${groupId}/description`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ description }),
  });
}
