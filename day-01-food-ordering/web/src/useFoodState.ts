import { useEffect, useState } from "react";
import type { FoodState } from "./types";

const RETRY_MS = 2000;

/** Nhận toàn bộ trạng thái từ server qua SSE và tự kết nối lại khi mất mạng. */
export function useFoodState() {
  const [state, setState] = useState<FoodState | null>(null);
  const [status, setStatus] = useState<"connecting" | "online" | "offline">(
    "connecting",
  );

  useEffect(() => {
    let source: EventSource;
    let retry: ReturnType<typeof setTimeout>;

    const connect = () => {
      source = new EventSource("/api/events");
      source.onmessage = (event) => {
        setState(JSON.parse(event.data));
        setStatus("online");
      };
      source.onerror = () => {
        setStatus("offline");
        // Trình duyệt tự thử lại khi rớt mạng, nhưng bỏ cuộc hẳn nếu nginx
        // trả 502 (API đang tắt), nên trường hợp đó phải tự kết nối lại.
        if (source.readyState === EventSource.CLOSED) {
          retry = setTimeout(connect, RETRY_MS);
        }
      };
    };

    connect();
    return () => {
      clearTimeout(retry);
      source.close();
    };
  }, []);

  return { state, status };
}
