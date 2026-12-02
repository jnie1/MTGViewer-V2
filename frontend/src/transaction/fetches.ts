import fetchApi from '@/fetch/api';
import type { ICardTransaction } from './types';

export function updateDescription(groupId: ICardTransaction['groupId'], description: string) {
  return fetchApi(`/logs/${groupId}/description`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ description }),
  });
}
const STORAGE_KEY = 'transactionSearch';
export function loadSavedSearch(): string {
  try {
    return sessionStorage.getItem(STORAGE_KEY) ?? '';
  } catch {
    return '';
  }
}

export function saveSearchTerm(name: string | null) {
  try {
    if (name) sessionStorage.setItem(STORAGE_KEY, name);
    else sessionStorage.removeItem(STORAGE_KEY);
  } catch {
    console.error('Failed to save search term to sessionStorage');
  }
}
