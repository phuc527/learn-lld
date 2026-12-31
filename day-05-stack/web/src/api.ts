import type { Kind, RaceResult, Snapshot, Value } from "./types";

const TIMEOUT_MS = 10_000;

// Mọi request của stack, kể cả đọc, chạy lần lượt. Nhờ vậy server nhận đúng thứ
// tự người dùng bấm, và kết quả cũ không về sau kết quả mới.
let queue: Promise<unknown> = Promise.resolve();

function inOrder<T>(method: string, path: string, body?: unknown) {
  const result = queue.then(() => send<T>(method, path, body));
  queue = result.catch(() => {}); // Một lệnh lỗi không được chặn các lệnh sau.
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
    throw new Error(
      method === "GET"
        ? "Không kết nối được máy chủ. Hãy thử lại."
        : "Không nhận được trả lời từ máy chủ, nên lệnh có thể đã chạy rồi. Hãy xem lại kết quả trước khi thử lại.",
      { cause },
    );
  }
  if (!res.ok) {
    throw new Error(
      data?.error ?? `Máy chủ đang lỗi (${res.status}). Hãy thử lại sau.`,
    );
  }
  return data;
}

export const getStack = (kind: Kind) =>
  inOrder<Snapshot>("GET", `/stacks/${kind}`);
export const push = (kind: Kind, value: Value) =>
  inOrder<Snapshot>("POST", `/stacks/${kind}/push`, { value });
export const pop = (kind: Kind) =>
  inOrder<{ popped: Value; stack: Snapshot }>("POST", `/stacks/${kind}/pop`);
export const clear = (kind: Kind) =>
  inOrder<Snapshot>("DELETE", `/stacks/${kind}`);

export const runRace = (items: number, workers: number) =>
  send<RaceResult>("POST", "/race", { items, workers });
