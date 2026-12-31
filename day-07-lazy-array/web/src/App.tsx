import type { CSSProperties, FormEvent } from "react";
import { ArrayRow } from "./ArrayRow";
import { formula, nameOf } from "./names";
import { Retry } from "./Retry";
import type { State } from "./types";
import { useArrays } from "./useArrays";

export function App() {
  const { state, notice, busy, reload, ...commands } = useArrays();

  async function retry() {
    // Nút "Tải lại" sắp biến mất, nên đưa con trỏ về đầu danh sách.
    if (await reload()) document.getElementById("arrays-title")?.focus();
  }

  function reset(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = String(new FormData(event.currentTarget).get("items"));
    // Thuộc tính pattern đã bảo đảm chỉ có số, dấu phẩy và khoảng trắng.
    void commands.reset(text.match(/-?\d+/g)!.map(Number));
  }

  return (
    <main>
      <header>
        <h1>Bên trong một Lazy Array</h1>
        <p>
          Map không tính gì cả. Bấm một ô “?” để đọc nó, và xem những ô nào được
          tính theo.
        </p>
      </header>
      <form className="source" onSubmit={reset}>
        <label htmlFor="items">
          Array nguồn mới (1 đến 12 số nguyên, từ -100 đến 100)
        </label>
        <input
          id="items"
          name="items"
          defaultValue="3, 1, 4, 1, 5, 9, 2, 6"
          pattern="[\s,]*-?\d{1,3}([\s,]+-?\d{1,3}){0,11}[\s,]*"
          title="Từ 1 đến 12 số nguyên từ -100 đến 100, cách nhau bằng dấu phẩy"
          autoComplete="off"
          required
        />
        <button>Đổi nguồn và bỏ mọi map</button>
      </form>
      <div className="summary">
        {state && (
          <p>
            Đã gọi hàm <strong>{state.calls}</strong> lần. Nếu map tính ngay:{" "}
            <strong>{state.eagerCalls}</strong> lần.
          </p>
        )}
        {/* Luôn có mặt, để trình đọc màn hình đọc được nội dung mới. */}
        <p role="status" className={notice?.isError ? "error" : undefined}>
          {state && notice && <span key={notice.id}>{notice.text}</span>}
        </p>
      </div>
      <section aria-labelledby="arrays-title" aria-busy={busy}>
        <h2 id="arrays-title" tabIndex={-1}>
          Các array
        </h2>
        {state ? (
          <ul className="arrays" style={cellWidth(state)}>
            {state.arrays.map((array) => (
              <ArrayRow
                key={array.id}
                name={nameOf(state.arrays, array.id)}
                title={formula(state.arrays, array)}
                array={array}
                onAt={(index) => commands.at(array.id, index)}
                onIndexOf={(value) => commands.indexOf(array.id, value)}
                onValues={() => commands.values(array.id)}
                onMap={(op, k) => commands.map(array.id, op, k)}
              />
            ))}
          </ul>
        ) : notice?.isError ? (
          <Retry error={notice.text} busy={busy} onRetry={retry} />
        ) : (
          <p className="empty">Đang tải các array…</p>
        )}
      </section>
    </main>
  );
}

/** Mọi ô rộng bằng nhau, đủ cho số dài nhất, để cùng vị trí thì thẳng cột. */
function cellWidth({ arrays }: State) {
  const lengths = arrays.flatMap(({ cells }) =>
    cells.map((cell) => String(cell ?? "?").length),
  );
  return { "--cell": `${Math.max(...lengths) + 2}ch` } as CSSProperties;
}
