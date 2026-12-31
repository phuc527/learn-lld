import type { Job, Kind } from "./types";

async function send(path: string, init: RequestInit): Promise<Response> {
  let res: Response;
  try {
    res = await fetch(`/api${path}`, init);
  } catch (cause) {
    throw new Error("Không kết nối được máy chủ. Hãy thử lại.", { cause });
  }
  if (!res.ok) {
    const data = await res.json().catch(() => null);
    throw new Error(data?.error ?? `Máy chủ báo lỗi ${res.status}.`);
  }
  return res;
}

export async function listJobs(signal: AbortSignal): Promise<Job[]> {
  return (await send("/jobs", { signal })).json();
}

export async function submitJob(key: string, kind: Kind) {
  const res = await send("/jobs", {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": key },
    body: JSON.stringify({ kind }),
  });
  const job: Job = await res.json();
  return { job, replayed: res.headers.has("Idempotent-Replayed") };
}

export async function retryJob(id: string) {
  await send(`/jobs/${id}/retry`, { method: "POST" });
}
