import type { Entry, FileContent, Listing } from "./types";

const TIMEOUT_MS = 10_000;

// Các lệnh ghi chạy lần lượt: nếu "lưu" đến server sau "đổi tên", nó sẽ tạo lại
// file ở đường dẫn cũ còn file mới giữ nội dung cũ.
let writes: Promise<unknown> = Promise.resolve();

function write<T>(method: string, path: string, body?: unknown): Promise<T> {
  const result = writes.then(() => send<T>(method, path, body));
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

const query = (params: Record<string, string>) =>
  new URLSearchParams(params).toString();

export function list(path: string) {
  return send<Listing>("GET", `/entries?${query({ path })}`);
}

export async function read(path: string) {
  await writes; // Không đọc bản cũ khi bản mới còn đang được lưu.
  return send<FileContent>("GET", `/files?${query({ path })}`);
}

export function createFile(path: string) {
  const body = { path, content: "", createOnly: true };
  return write<Entry>("PUT", "/files", body);
}

export function save(path: string, content: string) {
  return write<Entry>("PUT", "/files", { path, content });
}

export function createDir(path: string) {
  return write<Entry>("POST", "/dirs", { path });
}

export function move(from: string, to: string) {
  return write<Entry>("POST", "/move", { from, to });
}

export function remove(path: string, recursive: boolean) {
  const params = query({ path, recursive: String(recursive) });
  return write<void>("DELETE", `/entries?${params}`);
}
