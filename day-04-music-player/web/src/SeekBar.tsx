import { useEffect, useRef, useState } from "react";
import { formatTime, positionAt, type Item, type Snapshot } from "./types";

const COMMIT_MS = 200;

interface Props {
  snapshot: Snapshot;
  item: Item;
  onSeek: (positionMs: number) => Promise<unknown>;
}

export function SeekBar({ snapshot, item, onSeek }: Props) {
  const input = useRef<HTMLInputElement>(null);
  const [now, setNow] = useState(() => performance.now());
  // Giây đang kéo tới. null nghĩa là thanh chạy theo nhạc.
  const [draft, setDraft] = useState<number | null>(null);
  const edits = useRef(0);
  const dragging = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const playing = snapshot.state.status === "playing";

  useEffect(() => {
    if (!playing) return;
    const tick = setInterval(() => setNow(performance.now()), 250);
    return () => clearInterval(tick);
  }, [playing]);

  // Bài đổi thì thanh này bị gỡ, cú tua đang chờ không còn ý nghĩa.
  useEffect(() => () => clearTimeout(timer.current), []);

  // Chờ một nhịp, để giữ phím mũi tên chỉ gửi một lệnh.
  const commitSoon = () => {
    clearTimeout(timer.current);
    timer.current = setTimeout(async () => {
      const edit = edits.current;
      await onSeek(Number(input.current?.value) * 1000);
      // Người dùng đã kéo tiếp trong lúc chờ thì giữ vị trí họ đang kéo.
      if (edit === edits.current) setDraft(null);
    }, COMMIT_MS);
  };

  const startDrag = () => {
    const before = edits.current;
    dragging.current = true;
    const end = () => {
      removeEventListener("pointerup", end);
      removeEventListener("pointercancel", end);
      dragging.current = false;
      if (input.current && edits.current !== before) commitSoon();
    };
    // Nghe trên window, vì chuột có thể được thả ở ngoài thanh.
    addEventListener("pointerup", end);
    addEventListener("pointercancel", end);
  };

  const { durationMs } = item.track;
  const seconds = draft ?? Math.floor(positionAt(snapshot, now) / 1000);
  const position = formatTime(seconds * 1000);
  const duration = formatTime(durationMs);
  return (
    <div className="seek">
      <span aria-hidden="true">{position}</span>
      <input
        ref={input}
        type="range"
        aria-label="Vị trí phát"
        aria-valuetext={`${position} trên ${duration}`}
        min={0}
        max={Math.floor(durationMs / 1000)}
        value={seconds}
        onPointerDown={startDrag}
        onChange={(event) => {
          edits.current++;
          setDraft(Number(event.target.value));
          if (!dragging.current) commitSoon();
        }}
      />
      <span aria-hidden="true">{duration}</span>
    </div>
  );
}
