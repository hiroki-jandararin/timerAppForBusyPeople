import RoutineForm from '@/components/RoutineForm';
import { useAuth } from '@/contexts/AuthContext';
import { generateAiRoutine } from '@/features/ai/aiRoutineService';
import { useRoutineApi } from '@/features/api/useApiClients';
import { emitRoutineChanged } from '@/features/routines/routineEvents';
import { useUnsavedChangesGuard } from '@/features/routines/useUnsavedChangesGuard';
import { ApiError, type CreateRoutineInput } from '@timeapp/api-client';
import type { Routine } from '@timeapp/core';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useState } from 'react';
import { ActivityIndicator, View, StyleSheet } from 'react-native';
import { Colors } from '@/constants/colors';

export default function EditRoutineScreen() {
  const { token, signOut } = useAuth();
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const [routine, setRoutine] = useState<Routine | null>(null);
  const [isDirty, setIsDirty] = useState(false);
  useUnsavedChangesGuard(isDirty);

  const api = useRoutineApi();

  useEffect(() => {
    api.getById(id).then(setRoutine).catch((e) => {
      if (e instanceof ApiError && e.status === 401) signOut();
      else router.back();
    });
  }, [id]);

  if (!routine) {
    return (
      <View style={styles.center}>
        <ActivityIndicator color={Colors.orange} size="large" />
      </View>
    );
  }

  const aiGenerator = token
    ? (prompt: string, targetDurationSec?: number) => generateAiRoutine(token, prompt, targetDurationSec)
    : undefined;

  return (
    <RoutineForm
      title="ルーティン編集"
      onDirtyChange={setIsDirty}
      initialValues={routine}
      generateAiRoutine={aiGenerator}
      onSubmit={async (input: CreateRoutineInput) => {
        await api.update(id, input);
        emitRoutineChanged();
        router.back();
      }}
    />
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: Colors.bg },
});
