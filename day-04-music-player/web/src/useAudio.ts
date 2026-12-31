import { useEffect, useRef, useState } from "react";
import { audioUrl } from "./api";
import { currentItem, positionAt, type Snapshot } from "./types";

// Lệch ít hơn mức này thì để yên, vì mỗi lần chỉnh sẽ nghe tiếng ngắt.
const MAX_DRIFT = 0.5;

/** Cho thẻ <audio> của trình duyệt này chạy theo player trên server. */
export function useAudio(snapshot: Snapshot | null) {
  const ref = useRef<HTMLAudioElement>(null);
  const loaded = useRef("");
  const [muted, setMuted] = useState(false);
  // Trình duyệt chặn phát tiếng cho đến khi người dùng bấm vào trang.
  const [blocked, setBlocked] = useState(false);

  const play = (audio: HTMLAudioElement) =>
    audio.play().then(
      () => setBlocked(false),
      (cause) => {
        // Các lỗi khác, như mất mạng, được thử lại ở snapshot sau.
        if (cause.name === "NotAllowedError") setBlocked(true);
      },
    );

  useEffect(() => {
    const audio = ref.current;
    if (!audio || !snapshot) return;
    const { state } = snapshot;
    const track = currentItem(state)?.track;
    if (!track || state.status === "stopped") {
      audio.pause();
      return;
    }
    if (loaded.current !== track.id || audio.error) {
      audio.src = audioUrl(track.id);
      loaded.current = track.id;
    }
    const position = positionAt(snapshot, performance.now()) / 1000;
    const drifted = Math.abs(audio.currentTime - position) > MAX_DRIFT;
    if (drifted) audio.currentTime = position;
    // Máy này có thể hết bài sớm hơn server một chút. Gọi play() lúc đó sẽ phát
    // lại từ đầu, nên chờ server chuyển bài.
    const finished =
      (audio.ended && !drifted) || position > track.durationMs / 1000 - 0.1;
    if (state.status === "paused") {
      audio.pause();
    } else if (audio.paused && !finished) {
      play(audio);
    }
  }, [snapshot]);

  const silent = muted || blocked;
  const toggleSound = () => {
    const audio = ref.current;
    if (!audio) return;
    setMuted(!silent);
    setBlocked(false); // Nếu vẫn bị chặn, lần play() kế sẽ báo lại.
    // Đổi ngay trong lúc bấm, vì Safari chỉ cho phát tiếng ở thời điểm này.
    audio.muted = !silent;
    if (silent && snapshot?.state.status === "playing") play(audio);
  };

  return { ref, muted, blocked, toggleSound };
}
