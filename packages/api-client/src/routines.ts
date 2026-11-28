import type { Routine } from '@timeapp/core';
import type { ApiClientConfig, CreateRoutineInput, UpdateRoutineInput } from './types';
import { request } from './request';

export function routineApiClient(config: ApiClientConfig) {
  return {
    getAll(): Promise<Routine[]> {
      return request<Routine[]>(config, '/routines');
    },

    getById(id: string): Promise<Routine> {
      return request<Routine>(config, `/routines/${id}`);
    },

    create(input: CreateRoutineInput): Promise<Routine> {
      return request<Routine>(config, '/routines', {
        method: 'POST',
        body: JSON.stringify(input),
      });
    },

    update(id: string, input: UpdateRoutineInput): Promise<Routine> {
      return request<Routine>(config, `/routines/${id}`, {
        method: 'PUT',
        body: JSON.stringify(input),
      });
    },

    delete(id: string): Promise<void> {
      return request<void>(config, `/routines/${id}`, { method: 'DELETE' });
    },
  };
}
