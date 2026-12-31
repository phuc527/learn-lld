import { useState } from "react";
import { PushForm } from "./PushForm";
import { RacePanel } from "./RacePanel";
import { StackView } from "./StackView";
import type { Kind } from "./types";
import { useStack } from "./useStack";

const KINDS: { kind: Kind; label: string }[] = [
  { kind: "numbers", label: "Số" },
  { kind: "words", label: "Chữ" },
];

export function App() {
  const [kind, setKind] = useState<Kind>("numbers");
  const { stack, notice, busy, reload, push, pop, clear } = useStack(kind);

  async function retry() {
    if (busy) return;
    // Nút "Tải lại" sắp biến mất, nên đưa con trỏ về ô nhập.
    if (await reload()) document.getElementById("value")?.focus();
  }

  return (
    <main>
      <header>
        <h1>Bên trong một Min Stack</h1>
        <p>
          Push và Pop để xem stack phụ giữ giá trị nhỏ nhất như thế nào, mà
          không cần duyệt lại cả stack.
        </p>
      </header>
      <section className="panel" aria-labelledby="stack-title">
        <div className="row">
          <h2 id="stack-title">Stack</h2>
          <fieldset>
            <legend>Kiểu dữ liệu</legend>
            {KINDS.map((option) => (
              <label key={option.kind}>
                <input
                  type="radio"
                  name="kind"
                  checked={kind === option.kind}
                  onChange={() => setKind(option.kind)}
                />
                {option.label}
              </label>
            ))}
          </fieldset>
        </div>
        {kind === "words" && (
          <p className="empty">
            Chữ được so theo mã ký tự: chữ hoa đứng trước chữ thường, chữ có dấu
            đứng sau.
          </p>
        )}
        <div className="commands">
          <PushForm key={kind} kind={kind} onPush={push} />
          <button onClick={pop}>Pop</button>
          <button className="danger" onClick={clear}>
            Xóa hết
          </button>
        </div>
        {/* Luôn có mặt, để trình đọc màn hình đọc được nội dung mới. */}
        <p
          role="status"
          className={notice?.isError ? "notice error" : "notice"}
        >
          {notice && <span key={notice.id}>{notice.text}</span>}
        </p>
        <div aria-busy={busy}>
          {stack ? (
            <StackView stack={stack} />
          ) : notice?.isError ? (
            <button onClick={retry} aria-disabled={busy}>
              {busy ? "Đang tải lại…" : "Tải lại"}
            </button>
          ) : (
            <p className="empty">Đang tải stack…</p>
          )}
        </div>
      </section>
      <RacePanel />
    </main>
  );
}
