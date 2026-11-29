import { type ICard } from '@/cards/types';

export interface ICardTransaction {
  groupId: string;
  time: string;
  total: number;
  description?: string;
}

export interface IContainerTransfers {
  containerId: number;
  containerName: string;
  total: number;
  cards: ICardTransfer[];
}

export interface ICardTransfer {
  scryfallId: string;
  name: string;
  imageUrls: ICard['imageUrls'];
  delta: number;
  withContainerId?: number;
}

export interface ICardHistory {
  scryfallId: string;
  name: string;
  imageUrls: ICard['imageUrls'];
  transactions: ICardTransaction[];
}
