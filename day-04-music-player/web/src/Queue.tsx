import { useRef } from "react";
import * as api from "./api";
import { formatTime, type PlayerState, type RunCommand } from "./types";

interface Props {
  state: PlayerState;
  run: RunCommand;
}

export function Queue({ state, run }: Props) {
  const heading = useRef<HTMLHeadingElement>(null);
  const { queue, currentId, shuffle } = state;

  const remove = async (id: number, button: HTMLElement) => {
    if (!(await run(api.removeItem(id)))) return;
    // Nút vừa bấm biến mất cùng dòng của nó. Nếu người dùng đã sang chỗ khác
    // trong lúc chờ thì không kéo họ về.
    const focused = document.activeElement;
    if (focused === button || focused === document.body) {
      heading.current?.focus();
    }
  };

  return (
    <section className="panel" aria-labelledby="queue-title">
      <div className="row">
        <h2 id="queue-title" ref={heading} tabIndex={-1}>
          Hàng đợi
        </h2>
        <small>
          {queue.length} bài{shuffle && ", đã trộn thứ tự"}
        </small>
      </div>
      {queue.length === 0 && <p className="empty">Chưa có bài nào.</p>}
      <ol className="list">
        {queue.map(({ id, track }) => (
          <li key={id} className="row">
            <button
              className="name"
              aria-label={`Phát ${track.title}`}
              aria-current={id === currentId ? "true" : undefined}
              onClick={() => run(api.playItem(id))}
            >
              {track.title}
              <small>{formatTime(track.durationMs)}</small>
            </button>
            <button
              className="danger"
              aria-label={`Xóa ${track.title}`}
              // Cú bấm thứ hai của double-click sẽ rơi vào dòng vừa dồn lên.
              onClick={(event) =>
                event.detail < 2 && remove(id, event.currentTarget)
              }
            >
              Xóa
            </button>
          </li>
        ))}
      </ol>
    </section>
  );
}
