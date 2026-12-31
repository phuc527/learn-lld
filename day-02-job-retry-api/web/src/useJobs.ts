import { useCallback, useEffect, useState } from "react";
import { listJobs } from "./api";
import type { Job } from "./types";

const POLL_MS = 1000;
const TIMEOUT_MS = 5000;

/** Hỏi server mỗi giây. refresh() bỏ lượt đang chờ và hỏi lại ngay. */
export function useJobs() {
  const [jobs, setJobs] = useState<Job[] | null>(null);
  const [offline, setOffline] = useState(false);
  const [version, setVersion] = useState(0);

  useEffect(() => {
    const abort = new AbortController();
    let timer: ReturnType<typeof setTimeout>;

    const poll = async () => {
      try {
        const next = await listJobs(
          AbortSignal.any([abort.signal, AbortSignal.timeout(TIMEOUT_MS)]),
        );
        if (abort.signal.aborted) return;
        setJobs(next);
        setOffline(false);
      } catch {
        if (abort.signal.aborted) return;
        setOffline(true);
      }
      // Hẹn lượt sau khi lượt này xong, nên mạng chậm không làm dồn request.
      timer = setTimeout(poll, POLL_MS);
    };

    poll();
    return () => {
      abort.abort();
      clearTimeout(timer);
    };
  }, [version]);

  const refresh = useCallback(() => setVersion((v) => v + 1), []);
  return { jobs, offline, refresh };
}
