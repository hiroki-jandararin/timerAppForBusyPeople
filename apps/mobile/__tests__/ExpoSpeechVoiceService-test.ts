import { ExpoSpeechVoiceService } from '../features/voice/expoSpeechVoiceService';
import * as Speech from 'expo-speech';
import { Audio, InterruptionModeIOS } from 'expo-av';

jest.mock('expo-speech');
jest.mock('expo-av', () => ({
  Audio: { setAudioModeAsync: jest.fn().mockResolvedValue(undefined) },
  InterruptionModeIOS: { MixWithOthers: 0, DoNotMix: 1, DuckOthers: 2 },
}));

const flush = () => new Promise<void>((resolve) => setImmediate(resolve));

// 直近の Speech.speak に渡されたコールバックを取り出す
function lastSpeakOptions(): { onDone?: () => void; onStopped?: () => void; onError?: () => void } {
  const calls = (Speech.speak as jest.Mock).mock.calls;
  return calls[calls.length - 1][1];
}

function lastInterruptionMode(): number {
  const calls = (Audio.setAudioModeAsync as jest.Mock).mock.calls;
  return calls[calls.length - 1][0].interruptionModeIOS;
}

describe('ExpoSpeechVoiceService', () => {
  beforeEach(() => { jest.clearAllMocks(); });

  it('speak() が expo-speech の Speech.speak() を呼ぶ', async () => {
    const service = new ExpoSpeechVoiceService();
    service.speak('スクワット 30秒');
    await flush();
    expect(Speech.speak).toHaveBeenCalledWith('スクワット 30秒', expect.objectContaining({ language: 'ja-JP' }));
  });

  it('speak() を複数回呼ぶと都度 Speech.speak() が呼ばれる', async () => {
    const service = new ExpoSpeechVoiceService();
    service.speak('準備してください');
    service.speak('休憩、30秒');
    await flush();
    expect(Speech.speak).toHaveBeenCalledTimes(2);
  });

  describe('読み上げ中の他アプリ音声のダッキング', () => {
    it('読み上げ前に他の音を下げるモード（DuckOthers）へ切り替える', async () => {
      const service = new ExpoSpeechVoiceService();
      service.speak('スクワット');
      await flush();
      expect(lastInterruptionMode()).toBe(InterruptionModeIOS.DuckOthers);
      const setModeOrder = (Audio.setAudioModeAsync as jest.Mock).mock.invocationCallOrder[0];
      const speakOrder = (Speech.speak as jest.Mock).mock.invocationCallOrder[0];
      expect(setModeOrder).toBeLessThan(speakOrder);
    });

    it('読み上げが終わったら MixWithOthers に戻す', async () => {
      const service = new ExpoSpeechVoiceService();
      service.speak('スクワット');
      await flush();
      lastSpeakOptions().onDone?.();
      await flush();
      expect(lastInterruptionMode()).toBe(InterruptionModeIOS.MixWithOthers);
    });

    it('読み上げが中断・失敗した場合も MixWithOthers に戻す', async () => {
      const service = new ExpoSpeechVoiceService();
      service.speak('a');
      await flush();
      lastSpeakOptions().onStopped?.();
      await flush();
      expect(lastInterruptionMode()).toBe(InterruptionModeIOS.MixWithOthers);

      service.speak('b');
      await flush();
      lastSpeakOptions().onError?.();
      await flush();
      expect(lastInterruptionMode()).toBe(InterruptionModeIOS.MixWithOthers);
    });

    it('複数の読み上げが重なっている間は、すべて終わるまで戻さない', async () => {
      const service = new ExpoSpeechVoiceService();
      service.speak('a');
      service.speak('b');
      await flush();
      const [first, second] = (Speech.speak as jest.Mock).mock.calls.map((c) => c[1]);
      (Audio.setAudioModeAsync as jest.Mock).mockClear();

      first.onDone();
      await flush();
      expect(Audio.setAudioModeAsync).not.toHaveBeenCalled();

      second.onDone();
      await flush();
      expect(lastInterruptionMode()).toBe(InterruptionModeIOS.MixWithOthers);
    });

    it('音声モードの切り替えに失敗しても読み上げは行う', async () => {
      (Audio.setAudioModeAsync as jest.Mock).mockRejectedValueOnce(new Error('fail'));
      const service = new ExpoSpeechVoiceService();
      service.speak('スクワット');
      await flush();
      expect(Speech.speak).toHaveBeenCalledTimes(1);
    });
  });
});
