import { useCallback, useState } from "react";
import { Home } from "./Home";
import { usePeople } from "./usePeople";

interface Notice {
  id: number;
  text: string;
  isError: boolean;
}

export type Notify = (text: string, isError?: boolean) => void;

export interface Draft {
  text: string;
  sending: boolean;
}

const EMPTY: Draft = { text: "", sending: false };

export function App() {
  const [viewer, setViewer] = useState("an");
  const people = usePeople(viewer);
  const [notice, setNotice] = useState<Notice | null>(null);
  // Hai thứ dưới đây ở App, vì lệnh có thể còn chạy sau khi người dùng đổi sang
  // người khác rồi quay lại: bản nháp vẫn khóa, và feed vẫn được tải lại.
  const [drafts, setDrafts] = useState<Record<string, Draft>>({});
  const [revision, setRevision] = useState(0);

  const notify: Notify = useCallback(
    (text, isError = false) =>
      setNotice((old) => ({ id: (old?.id ?? 0) + 1, text, isError })),
    [],
  );

  return (
    <main>
      <header>
        <h1>Twitter thu nhỏ</h1>
        {people.everyone.length > 0 && (
          <label className="viewer">
            Bạn đang là
            <select
              value={viewer}
              onChange={(event) => {
                setViewer(event.target.value);
                setNotice(null);
              }}
            >
              {people.everyone.map(({ id, name }) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </select>
          </label>
        )}
      </header>
      {/* Luôn có mặt, để trình đọc màn hình đọc được nội dung mới. */}
      <p role="status" className={notice?.isError ? "notice error" : "notice"}>
        {notice && <span key={notice.id}>{notice.text}</span>}
      </p>
      {/* key: người dùng mới có feed mới, không dùng lại gì của người cũ. */}
      <Home
        key={viewer}
        viewer={viewer}
        people={people}
        draft={drafts[viewer] ?? EMPTY}
        onDraft={(draft) => setDrafts((old) => ({ ...old, [viewer]: draft }))}
        revision={revision}
        onWritten={() => setRevision((n) => n + 1)}
        notify={notify}
      />
    </main>
  );
}
