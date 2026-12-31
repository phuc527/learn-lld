import { useEffect, useState } from "react";
import { getPlayer } from "./api";
import { positionAt, currentItem } from "./types";
import type { PlayerState, RunCommand, Snapshot } from "./types";

const POLL_MS = 1000;
const ERROR_MS = 8000;

/** Hỏi lại sau 1 giây, hoặc sớm hơn nếu bài đang phát sắp hết. */
function nextPoll(snapshot: Snapshot | null) {
  if (!snapshot) return 0;
  const { state, at } = snapshot;
  const item = currentItem(state);
  if (state.status !== "playing" || !item) return POLL_MS;
  const left = item.track.durationMs - positionAt(snapshot, at);
  return Math.min(POLL_MS, left + 50);
}

/** Giữ trạng thái player của server và gửi lệnh tới nó. */
export function usePlayer() {
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null);
  const [failures, setFailures] = useState(0);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(0);

  const apply = (state: PlayerState) => {
    setSnapshot({ state, at: performance.now() });
    setFailures(0);
  };

  // Mỗi snapshot hẹn đúng một lượt hỏi. Khi có snapshot mới, ví dụ từ một lệnh,
  // lượt cũ bị bỏ, nên kết quả cũ về trễ không đè lên kết quả của lệnh.
  useEffect(() => {
    let stale = false;
    const timer = setTimeout(
      async () => {
        try {
          const state = await getPlayer();
          if (!stale) apply(state);
        } catch {
          if (!stale) setFailures((n) => n + 1);
        }
      },
      failures > 0 ? POLL_MS : nextPoll(snapshot),
    );
    return () => {
      stale = true;
      clearTimeout(timer);
    };
  }, [snapshot, failures]);

  // Trạng thái luôn được cập nhật lại, nên lỗi của lệnh cũ không cần ở lại mãi.
  useEffect(() => {
    if (!error) return;
    const timer = setTimeout(() => setError(""), ERROR_MS);
    return () => clearTimeout(timer);
  }, [error]);

  const run: RunCommand = async (command) => {
    setPending((n) => n + 1);
    setError("");
    try {
      apply(await command);
      return true;
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Có lỗi xảy ra.");
      return false;
    } finally {
      setPending((n) => n - 1);
    }
  };

  return { snapshot, offline: failures > 0, error, busy: pending > 0, run };
}
