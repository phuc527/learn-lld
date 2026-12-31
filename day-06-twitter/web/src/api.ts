import type { Page, Person, Posted, Strategy } from "./types";

const TIMEOUT_MS = 10_000;

export const PAGE_SIZE = 10;

// Các lệnh ghi chạy lần lượt, để server nhận đúng thứ tự người dùng bấm.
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

const user = (id: string) => `/users/${encodeURIComponent(id)}`;

export const getPeople = (viewer: string) =>
  send<Person[]>("GET", `${user(viewer)}/people`);
export const getFeed = (viewer: string, strategy: Strategy, before: number) =>
  send<Page>(
    "GET",
    `${user(viewer)}/feed?strategy=${strategy}&before=${before}&limit=${PAGE_SIZE}`,
  );

export const post = (viewer: string, text: string) =>
  inOrder<Posted>("POST", `${user(viewer)}/tweets`, { text });
export const removeTweet = (viewer: string, id: number) =>
  inOrder<null>("DELETE", `${user(viewer)}/tweets/${id}`);
export const setFollow = (viewer: string, other: string, follow: boolean) =>
  inOrder<Person[]>(
    follow ? "PUT" : "DELETE",
    `${user(viewer)}/following/${encodeURIComponent(other)}`,
  );
