import { Controls } from "./Controls";
import { Library } from "./Library";
import { Queue } from "./Queue";
import { useAudio } from "./useAudio";
import { usePlayer } from "./usePlayer";

export function App() {
  const { snapshot, offline, error, busy, run } = usePlayer();
  const sound = useAudio(snapshot);
  const silent = sound.muted || sound.blocked;
  const problem = offline ? "Mất kết nối máy chủ, đang thử lại…" : error;

  return (
    <main>
      <header className="row">
        <div>
          <h1>Trình phát nhạc</h1>
          <p>Mọi tab điều khiển chung một trình phát trên server.</p>
        </div>
        <button onClick={sound.toggleSound}>
          {silent ? "Bật tiếng trên máy này" : "Tắt tiếng trên máy này"}
        </button>
      </header>
      <audio ref={sound.ref} muted={sound.muted} preload="auto" />

      <div role="alert">{problem && <p className="banner">{problem}</p>}</div>
      <div role="status">
        {sound.blocked && (
          <p className="notice">
            Trình duyệt đang chặn âm thanh. Bấm “Bật tiếng trên máy này” để
            nghe.
          </p>
        )}
      </div>

      {snapshot ? (
        <div className="layout">
          <Controls snapshot={snapshot} busy={busy} run={run} />
          <Queue state={snapshot.state} run={run} />
          <Library run={run} />
        </div>
      ) : (
        !offline && <p role="status">Đang tải trình phát…</p>
      )}
    </main>
  );
}
