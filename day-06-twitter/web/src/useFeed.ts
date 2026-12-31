import { useCallback, useEffect, useRef, useState } from "react";
import { getFeed, PAGE_SIZE } from "./api";
import type { Page, Strategy } from "./types";

const POLL_MS = 5_000;

/** revision tăng sau mỗi lệnh ghi, để feed tải lại. */
export function useFeed(viewer: string, strategy: Strategy, revision: number) {
  // Lưu kèm strategy, để chi phí luôn được ghi đúng cách đã tạo ra nó.
  const [feed, setFeed] = useState<(Page & { strategy: Strategy }) | null>(
    null,
  );
  const [fresh, setFresh] = useState(0);
  const [error, setError] = useState("");
  const [moreError, setMoreError] = useState("");
  const [busy, setBusy] = useState(false);
  // Chỉ lần tải gần nhất được ghi kết quả; các lần cũ về muộn thì bỏ.
  const turn = useRef(0);
  const newest = useRef<number | null>(null); // null là chưa tải được lần nào.
  // Một lần tải bắt đầu trước khi xóa vẫn có thể mang tweet đã xóa về.
  const removed = useRef(new Set<number>());

  const load = useCallback(
    async (before: number) => {
      const mine = ++turn.current;
      const fail = before ? setMoreError : setError;
      setBusy(true);
      try {
        const page = await getFeed(viewer, strategy, before);
        if (mine !== turn.current) return null;
        const tweets = page.tweets.filter((t) => !removed.current.has(t.id));
        if (before === 0) {
          newest.current = Math.max(
            newest.current ?? 0,
            page.tweets[0]?.id ?? 0,
          );
          setFresh(0);
          setMoreError("");
        }
        setFeed((old) => ({
          ...page,
          strategy,
          tweets: before && old ? [...old.tweets, ...tweets] : tweets,
        }));
        fail("");
        return tweets;
      } catch (cause) {
        if (mine === turn.current) fail((cause as Error).message);
        return null;
      } finally {
        if (mine === turn.current) setBusy(false);
      }
    },
    [viewer, strategy],
  );

  useEffect(() => {
    void load(0);
    return () => {
      turn.current++; // Bỏ kết quả của lần tải đang chạy.
    };
  }, [load, revision]);

  // Chỉ báo có tweet mới, không tự chèn vào, để chỗ đang đọc không bị đẩy đi.
  useEffect(() => {
    let polling = false;
    const timer = setInterval(async () => {
      if (document.hidden || polling || newest.current === null) return;
      polling = true;
      const asked = turn.current;
      const page = await getFeed(viewer, strategy, 0).catch(() => null);
      polling = false;
      if (!page || asked !== turn.current) return;
      const seen = newest.current;
      setFresh(page.tweets.filter((t) => t.id > seen).length);
    }, POLL_MS);
    return () => clearInterval(timer);
  }, [viewer, strategy]);

  return {
    feed,
    error,
    moreError,
    busy,
    // Một trang chỉ có PAGE_SIZE tweet, nên số thật có thể nhiều hơn.
    fresh: fresh === PAGE_SIZE ? `${fresh}+` : fresh,
    reload: () => load(0),
    loadMore: () => (feed && !busy ? load(feed.nextBefore) : null),
    remove(id: number) {
      removed.current.add(id);
      setFeed(
        (old) =>
          old && { ...old, tweets: old.tweets.filter((t) => t.id !== id) },
      );
    },
  };
}
