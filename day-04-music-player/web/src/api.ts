import type { PlayerState, Repeat, Track } from "./types";

const TIMEOUT_MS = 10_000;

// Các lệnh chạy lần lượt, để server nhận đúng thứ tự người dùng bấm và kết quả
// cũ không về sau kết quả mới.
let writes: Promise<unknown> = Promise.resolve();

function command(method: string, path: string, body?: unknown) {
  const result = writes.then(() => send<PlayerState>(method, path, body));
  writes = result.catch(() => {}); // Một lệnh lỗi không được chặn các lệnh sau.
  return result;
}

async function send<T>(
  method: string,
  path: string,
  body?: unknown,
): Promise<T> {
  let res: Response;
  let data;
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers: body ? { "Content-Type": "application/json" } : undefined,
      body: body ? JSON.stringify(body) : undefined,
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    // Đọc body cũng có thể hết giờ. Trang lỗi của nginx không phải JSON.
    const text = await res.text();
    const isJson = res.headers.get("Content-Type")?.includes("json");
    data = isJson ? JSON.parse(text) : null;
  } catch (cause) {
    throw new Error("Không kết nối được máy chủ. Hãy thử lại.", { cause });
  }
  if (!res.ok) {
    const message = data?.error ?? `Máy chủ báo lỗi ${res.status}.`;
    throw new Error(message.charAt(0).toUpperCase() + message.slice(1));
  }
  return data;
}

export const audioUrl = (trackId: string) => `/api/tracks/${trackId}/audio`;

export const getTracks = () => send<Track[]>("GET", "/tracks");
export const getPlayer = () => send<PlayerState>("GET", "/player");

export const play = () => command("POST", "/player/play");
export const pause = () => command("POST", "/player/pause");
export const stop = () => command("POST", "/player/stop");
export const next = () => command("POST", "/player/next");
export const previous = () => command("POST", "/player/previous");

export const seek = (itemId: number, positionMs: number) =>
  command("PUT", "/player/position", { itemId, positionMs });
export const setModes = (modes: { shuffle?: boolean; repeat?: Repeat }) =>
  command("PATCH", "/player/modes", modes);

export const addTrack = (trackId: string) =>
  command("POST", "/queue", { trackId });
export const playItem = (id: number) => command("POST", `/queue/${id}/play`);
export const removeItem = (id: number) => command("DELETE", `/queue/${id}`);
