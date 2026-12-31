import { useRef, useState } from "react";
import { Retry } from "./Retry";
import type { Person } from "./types";
import type { usePeople } from "./usePeople";

interface Props {
  viewer: string;
  state: ReturnType<typeof usePeople>;
  onFollow: (person: Person) => Promise<void>;
}

export function People({ viewer, state, onFollow }: Props) {
  const { people, error, busy, load } = state;
  const title = useRef<HTMLHeadingElement>(null);
  // Người đang chờ kết quả, để bấm nhanh hai lần không follow rồi bỏ follow.
  const [waiting, setWaiting] = useState<string[]>([]);

  async function retry() {
    // Nút "Tải lại" sẽ biến mất, nên đưa con trỏ về tiêu đề.
    if (await load()) title.current?.focus();
  }

  async function toggle(person: Person) {
    if (waiting.includes(person.id)) return;
    setWaiting((ids) => [...ids, person.id]);
    await onFollow(person);
    setWaiting((ids) => ids.filter((id) => id !== person.id));
  }

  return (
    <section className="panel" aria-labelledby="people-title">
      <h2 id="people-title" ref={title} tabIndex={-1}>
        Mọi người
      </h2>
      {error && <Retry error={error} busy={busy} onRetry={retry} />}
      {!people && !error && <p className="empty">Đang tải…</p>}
      <ul className="people">
        {people?.map((person) => {
          const verb = person.following ? "Bỏ follow" : "Follow";
          return (
            <li key={person.id} className="row">
              <p>
                <strong>{person.name}</strong>
                {person.id === viewer && " (bạn)"}
                <small>{person.followers} follower</small>
              </p>
              {person.id !== viewer && (
                <button
                  className={person.following ? undefined : "primary"}
                  aria-label={`${verb} ${person.name}`}
                  aria-disabled={waiting.includes(person.id)}
                  onClick={() => toggle(person)}
                >
                  {verb}
                </button>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
