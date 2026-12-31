import * as api from "./api";
import { SeekBar } from "./SeekBar";
import {
  currentItem,
  type PlayerState,
  type Repeat,
  type RunCommand,
  type Snapshot,
} from "./types";

interface Props {
  snapshot: Snapshot;
  busy: boolean;
  run: RunCommand;
}

const statusText = {
  stopped: "Đã dừng",
  playing: "Đang phát",
  paused: "Tạm dừng",
};

export function Controls({ snapshot, busy, run }: Props) {
  const { state } = snapshot;
  const item = currentItem(state);
  const playing = state.status === "playing";
  // Giữ nút bấm được bằng Tab khi hàng đợi trống, chỉ chặn lệnh.
  const button = (label: string, command: () => Promise<PlayerState>) => ({
    children: label,
    "aria-disabled": !item,
    onClick: () => item && run(command()),
  });

  return (
    <section className="panel player" aria-label="Điều khiển" aria-busy={busy}>
      {/* Chỉ đọc phần vừa đổi, không đọc lại tên bài mỗi lần tạm dừng. */}
      <div role="status" aria-atomic="false">
        <small>{statusText[state.status]}</small>
        <h2>{item ? item.track.title : "Hàng đợi đang trống"}</h2>
        <p>{item ? item.track.artist : "Thêm một bài từ thư viện để phát."}</p>
      </div>
      {item && (
        <SeekBar
          key={item.id}
          snapshot={snapshot}
          item={item}
          onSeek={(positionMs) => run(api.seek(item.id, positionMs))}
        />
      )}
      <div className="actions">
        <button {...button("Bài trước", api.previous)} />
        <button
          className="primary play"
          {...button(
            playing ? "Tạm dừng" : "Phát",
            playing ? api.pause : api.play,
          )}
        />
        <button {...button("Bài sau", api.next)} />
        <button {...button("Dừng", api.stop)} />
      </div>
      <div className="actions">
        <button
          aria-pressed={state.shuffle}
          onClick={() => run(api.setModes({ shuffle: !state.shuffle }))}
        >
          Trộn bài
        </button>
        <label>
          Lặp lại{" "}
          <select
            value={state.repeat}
            onChange={(event) =>
              run(api.setModes({ repeat: event.target.value as Repeat }))
            }
          >
            <option value="off">Không lặp</option>
            <option value="all">Cả hàng đợi</option>
            <option value="one">Một bài</option>
          </select>
        </label>
      </div>
    </section>
  );
}
