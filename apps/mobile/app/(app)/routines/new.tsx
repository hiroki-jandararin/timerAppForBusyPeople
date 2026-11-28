import RoutineForm from '@/components/RoutineForm';
import { useAuth } from '@/contexts/AuthContext';
import { consumePendingAiRoutine } from '@/features/ai/aiRoutineStore';
import { generateAiRoutine } from '@/features/ai/aiRoutineService';
import { useRoutineApi } from '@/features/api/useApiClients';
import { emitRoutineChanged } from '@/features/routines/routineEvents';
import { useUnsavedChangesGuard } from '@/features/routines/useUnsavedChangesGuard';
import { type CreateRoutineInput } from '@timeapp/api-client';
import { ROUTINE_TEMPLATES, createRoutineFromTemplate } from '@timeapp/core';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';

export default function NewRoutineScreen() {
  const { token } = useAuth();
  const router = useRouter();
  const [isDirty, setIsDirty] = useState(false);
  useUnsavedChangesGuard(isDirty);
  const { templateId } = useLocalSearchParams<{ templateId?: string }>();

  const api = useRoutineApi();

  const pendingAiRoutine = consumePendingAiRoutine();
  const template = templateId ? ROUTINE_TEMPLATES.find((t) => t.id === templateId) : undefined;
  const initialValues = pendingAiRoutine ?? (template ? createRoutineFromTemplate(template) : undefined);

  const aiGenerator = token
    ? (prompt: string, targetDurationSec?: number) => generateAiRoutine(token, prompt, targetDurationSec)
    : undefined;

  return (
    <RoutineForm
      title="ルーティン作成"
      onDirtyChange={setIsDirty}
      initialValues={initialValues}
      generateAiRoutine={aiGenerator}
      onSubmit={async (input: CreateRoutineInput) => {
        await api.create(input);
        emitRoutineChanged();
        router.dismissAll();
      }}
    />
  );
}
