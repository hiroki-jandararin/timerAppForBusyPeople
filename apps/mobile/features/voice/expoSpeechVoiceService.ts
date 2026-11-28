import * as Speech from 'expo-speech';
import { Audio, InterruptionModeIOS } from 'expo-av';
import type { VoiceService } from '@timeapp/core';

// SilentAudioService と同じ設定。interruptionModeIOS だけを読み上げ中に切り替える
const BASE_AUDIO_MODE = {
  staysActiveInBackground: true,
  playsInSilentModeIOS: true,
} as const;

export class ExpoSpeechVoiceService implements VoiceService {
  private speakingCount = 0;

  speak(text: string): void {
    void this.beginSpeaking().then(() => {
      const end = () => void this.endSpeaking();
      Speech.speak(text, { language: 'ja-JP', onDone: end, onStopped: end, onError: end });
    });
  }

  stop(): void {
    Speech.stop();
  }

  // 読み上げ中だけ他アプリの音声（音楽など）を下げる
  private async beginSpeaking(): Promise<void> {
    this.speakingCount++;
    if (this.speakingCount === 1) {
      await this.setInterruptionMode(InterruptionModeIOS.DuckOthers);
    }
  }

  private async endSpeaking(): Promise<void> {
    this.speakingCount = Math.max(0, this.speakingCount - 1);
    if (this.speakingCount === 0) {
      await this.setInterruptionMode(InterruptionModeIOS.MixWithOthers);
    }
  }

  private async setInterruptionMode(interruptionModeIOS: InterruptionModeIOS): Promise<void> {
    try {
      await Audio.setAudioModeAsync({ ...BASE_AUDIO_MODE, interruptionModeIOS });
    } catch (e) {
      console.error('音声モードの切り替えに失敗しました', e);
    }
  }
}
