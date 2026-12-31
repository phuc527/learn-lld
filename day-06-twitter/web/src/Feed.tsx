import { useEffect, useState } from "react";
import type { Notify } from "./App";
import { DeleteDialog } from "./DeleteDialog";
import { Retry } from "./Retry";
import type { Posted, Strategy, Tweet } from "./types";
import type { useFeed } from "./useFeed";

const time = new Intl.DateTimeFormat("vi", {
  dateStyle: "short",
  timeStyle: "short",
});

interface FocusTarget {
  id: string;
  from: Element | null; // Nơi con trỏ đang đứng lúc bấm.
}

interface Props {
  viewer: string;
  state: ReturnType<typeof useFeed>;
  strategy: Strategy;
  onStrategy: (strategy: Strategy) => void;
  writes: Posted["writes"] | null;
  notify: Notify;
}

export function Feed(props: Props) {
  const { viewer, strategy, writes, notify } = props;
  const { feed, fresh, error, moreError, busy } = props.state;
  const [deleting, setDeleting] = useState<Tweet | null>(null);
  // Nút vừa bấm có thể biến mất, nên chỉ định chỗ để đưa con trỏ tới sau khi vẽ.
  const [focusOn, setFocusOn] = useState<FocusTarget | null>(null);

  useEffect(() => {
    if (!focusOn) return;
    // Trong lúc chờ, người dùng có thể đã sang chỗ khác: đừng kéo họ về.
    const now = document.activeElement;
    if (now === document.body || now === focusOn.from)
      document.getElementById(focusOn.id)?.focus();
  }, [focusOn]);

  const focusTweet = (from: Element | null, tweet?: Tweet) =>
    setFocusOn({ from, id: tweet ? `tweet-${tweet.id}` : "feed-title" });

  async function reloadAndFocus() {
    const from = document.activeElement;
    const tweets = await props.state.reload();
    if (tweets) focusTweet(from, tweets[0]);
  }

  async function showMore() {
    const from = document.activeElement;
    const tweets = await props.state.loadMore();
    if (tweets) focusTweet(from, tweets[0]);
  }

  function onDeleted(tweet: Tweet) {
    const list = feed?.tweets ?? [];
    const i = list.findIndex((t) => t.id === tweet.id);
    props.state.remove(tweet.id);
    notify("Đã xóa tweet.");
    focusTweet(document.activeElement, list[i + 1] ?? list[i - 1]);
  }

  return (
    <section className="panel" aria-labelledby="feed-title">
      <h2 id="feed-title" tabIndex={-1}>
        Feed
      </h2>
      <fieldset>
        <legend>Cách tạo feed</legend>
        {(["pull", "push"] as const).map((name) => (
          <label key={name}>
            <input
              type="radio"
              name="strategy"
              checked={strategy === name}
              onChange={() => props.onStrategy(name)}
            />
            {name === "pull" ? "Pull: gộp lúc đọc" : "Push: ghi sẵn lúc đăng"}
          </label>
        ))}
      </fieldset>
      <p role="status" className="cost">
        {feed &&
          `Trang vừa tải bằng ${feed.strategy === "pull" ? "Pull" : "Push"}: mở ${feed.cost.lists} danh sách, đọc ${feed.cost.tweets} tweet. `}
        {writes &&
          `Tweet vừa đăng: Pull ghi ${writes.pull} danh sách, Push ghi ${writes.push} hộp thư.`}
      </p>
      <div role="status" className="fresh">
        {fresh !== 0 && (
          <button className="primary" onClick={reloadAndFocus}>
            Có {fresh} tweet mới
          </button>
        )}
      </div>
      {error && <Retry error={error} busy={busy} onRetry={reloadAndFocus} />}
      {!feed && !error && <p className="empty">Đang tải feed…</p>}
      {feed?.tweets.length === 0 && feed.nextBefore === 0 && (
        <p className="empty">
          Chưa có tweet nào. Hãy follow ai đó hoặc đăng tweet đầu tiên.
        </p>
      )}
      {feed && (
        <ol className="tweets" aria-busy={busy}>
          {feed.tweets.map((tweet) => (
            <li key={tweet.id} id={`tweet-${tweet.id}`} tabIndex={-1}>
              <div className="row">
                <p>
                  <strong>{tweet.author.name}</strong>{" "}
                  <small>
                    <time dateTime={tweet.createdAt}>
                      {time.format(new Date(tweet.createdAt))}
                    </time>
                  </small>
                </p>
                {tweet.author.id === viewer && (
                  <button
                    className="danger"
                    aria-label={`Xóa tweet: ${tweet.text.slice(0, 40)}`}
                    onClick={() => setDeleting(tweet)}
                  >
                    Xóa
                  </button>
                )}
              </div>
              <p className="text">{tweet.text}</p>
            </li>
          ))}
        </ol>
      )}
      {feed && feed.nextBefore !== 0 && (
        <div className="more">
          {moreError && (
            <p role="alert" className="error">
              {busy ? "Đang tải lại…" : moreError}
            </p>
          )}
          <button onClick={showMore} aria-disabled={busy}>
            Xem thêm
          </button>
        </div>
      )}
      {deleting && (
        <DeleteDialog
          viewer={viewer}
          tweet={deleting}
          onClose={() => setDeleting(null)}
          onDeleted={onDeleted}
        />
      )}
    </section>
  );
}
