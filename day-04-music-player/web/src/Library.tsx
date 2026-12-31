import { useEffect, useState } from "react";
import * as api from "./api";
import { formatTime, type RunCommand, type Track } from "./types";

interface Props {
  run: RunCommand;
}

export function Library({ run }: Props) {
  const [tracks, setTracks] = useState<Track[] | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [message, setMessage] = useState("");

  // Thư viện không đổi, nên chỉ cần tải thành công một lần.
  useEffect(() => {
    let retry: ReturnType<typeof setTimeout>;
    let stale = false;
    api.getTracks().then(
      (list) => !stale && setTracks(list),
      () => {
        if (!stale) retry = setTimeout(() => setAttempt((n) => n + 1), 1000);
      },
    );
    return () => {
      stale = true;
      clearTimeout(retry);
    };
  }, [attempt]);

  const add = async (track: Track) => {
    setMessage("");
    if (await run(api.addTrack(track.id))) {
      setMessage(`Đã thêm ${track.title}.`);
    }
  };

  return (
    <section className="panel" aria-labelledby="library-title">
      <div className="row">
        <h2 id="library-title">Thư viện</h2>
        <small role="status">{message}</small>
      </div>
      {!tracks && (
        <p className="empty">
          {attempt > 0
            ? "Chưa tải được thư viện, đang thử lại…"
            : "Đang tải thư viện…"}
        </p>
      )}
      <ul className="list">
        {tracks?.map((track) => (
          <li key={track.id} className="row">
            <div>
              <strong>{track.title}</strong>
              <small>
                {track.artist}, {formatTime(track.durationMs)}
              </small>
            </div>
            <button
              aria-label={`Thêm ${track.title}`}
              onClick={() => add(track)}
            >
              Thêm
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}
