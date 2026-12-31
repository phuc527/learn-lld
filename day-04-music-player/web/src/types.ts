export interface Track {
  id: string;
  title: string;
  artist: string;
  durationMs: number;
}

export interface Item {
  id: number;
  track: Track;
}

export type Repeat = "off" | "all" | "one";

export interface PlayerState {
  status: "stopped" | "playing" | "paused";
  shuffle: boolean;
  repeat: Repeat;
  positionMs: number;
  /** 0 khi hàng đợi trống. */
  currentId: number;
  /** Theo thứ tự sẽ phát. */
  queue: Item[];
}

/** Trạng thái từ server và lúc nhận được, theo performance.now(). */
export interface Snapshot {
  state: PlayerState;
  at: number;
}

/** Chạy một lệnh và cập nhật giao diện. Trả về true nếu thành công. */
export type RunCommand = (command: Promise<PlayerState>) => Promise<boolean>;

export const currentItem = ({ queue, currentId }: PlayerState) =>
  queue.find((item) => item.id === currentId);

/** Vị trí đang phát, tính tiếp từ snapshot giống cách server tính. */
export function positionAt({ state, at }: Snapshot, now: number) {
  const elapsed = state.status === "playing" ? Math.max(0, now - at) : 0;
  const duration = currentItem(state)?.track.durationMs ?? 0;
  return Math.min(state.positionMs + elapsed, duration);
}

export function formatTime(ms: number) {
  const seconds = Math.floor(ms / 1000);
  const rest = String(seconds % 60).padStart(2, "0");
  return `${Math.floor(seconds / 60)}:${rest}`;
}
