import type { Routine } from '@timeapp/core';
import { request } from './request';
import type { ApiClientConfig, ShareState, SharedRoutinePreview } from './types';

export function shareApiClient(config: ApiClientConfig) {
  return {
    getState(routineId: string): Promise<ShareState> {
      return request<ShareState>(config, `/routines/${routineId}/share`);
    },

    issue(routineId: string): Promise<{ token: string }> {
      return request<{ token: string }>(config, `/routines/${routineId}/share`, { method: 'POST' });
    },

    revoke(routineId: string): Promise<void> {
      return request<void>(config, `/routines/${routineId}/share`, { method: 'DELETE' });
    },

    // トークンはログやパスに残らないよう、ボディで送る
    preview(token: string): Promise<SharedRoutinePreview> {
      return request<SharedRoutinePreview>(config, '/shares/preview', {
        method: 'POST',
        body: JSON.stringify({ token }),
      });
    },

    importRoutine(token: string): Promise<Routine> {
      return request<Routine>(config, '/shares/import', {
        method: 'POST',
        body: JSON.stringify({ token }),
      });
    },
  };
}
