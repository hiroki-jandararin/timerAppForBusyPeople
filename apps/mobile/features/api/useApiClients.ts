import { useAuth } from '@/contexts/AuthContext';
import { routineApiClient, shareApiClient, workoutHistoryApiClient } from '@timeapp/api-client';

const API_BASE_URL = process.env.EXPO_PUBLIC_API_BASE_URL ?? 'http://localhost:8080';

export function useRoutineApi() {
  const { token } = useAuth();
  return routineApiClient({ baseUrl: API_BASE_URL, getToken: () => token });
}

export function useWorkoutHistoryApi() {
  const { token } = useAuth();
  return workoutHistoryApiClient({ baseUrl: API_BASE_URL, getToken: () => token });
}

export function useShareApi() {
  const { token } = useAuth();
  return shareApiClient({ baseUrl: API_BASE_URL, getToken: () => token });
}
