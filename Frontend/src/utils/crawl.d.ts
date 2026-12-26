export const LOST_AFTER_MS: number;
export function isOpen(run: any): boolean;
export function outcome(run: any, now?: number): {
  kind: 'active' | 'lost' | 'failed' | 'hold' | 'same' | 'items' | 'done';
  items?: number;
  error?: string;
  until?: string;
  failures?: number;
};
export function nextCron(expression: string, after?: number): number | null;
export function createLanes(): { place(runs: any[], now?: number): void; get(id: string): number | undefined };
