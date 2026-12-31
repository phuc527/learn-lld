import { formatSize, type Entry } from "./types";

interface Props {
  entries: Entry[];
  openPath?: string;
  onOpen: (entry: Entry) => void;
  onMove: (entry: Entry) => void;
  onRemove: (entry: Entry) => void;
}

export function EntryList(props: Props) {
  if (props.entries.length === 0) {
    return <p className="empty">Thư mục này trống. Tạo mục đầu tiên ở trên.</p>;
  }
  return (
    <ul className="entries">
      {props.entries.map((entry) => (
        <li key={entry.path} className="row">
          <button
            className="name"
            aria-current={entry.path === props.openPath ? "true" : undefined}
            onClick={() => props.onOpen(entry)}
          >
            {entry.name}
            <small>
              {entry.kind === "dir"
                ? `Thư mục, ${entry.items} mục, ${formatSize(entry.size)}`
                : `File, ${formatSize(entry.size)}`}
            </small>
          </button>
          <span className="actions">
            <button
              aria-label={`Di chuyển ${entry.name}`}
              onClick={() => props.onMove(entry)}
            >
              Di chuyển
            </button>
            <button
              className="danger"
              aria-label={`Xóa ${entry.name}`}
              onClick={() => props.onRemove(entry)}
            >
              Xóa
            </button>
          </span>
        </li>
      ))}
    </ul>
  );
}
