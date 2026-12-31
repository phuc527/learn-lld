import { useState, type FormEvent } from "react";
import type { ArrayView, Op } from "./types";

interface Props {
  name: string;
  title: string;
  array: ArrayView;
  onAt: (index: number) => void;
  onIndexOf: (value: number) => void;
  onValues: () => void;
  onMap: (op: Op, k: number) => Promise<void>;
}

const OPS: Record<Op, { label: string; min: number; max: number }> = {
  add: { label: "x + k", min: -100, max: 100 },
  mul: { label: "x × k", min: -10, max: 10 },
  mod: { label: "x mod k", min: 2, max: 10 },
};

export function ArrayRow({ name, title, array, ...on }: Props) {
  const { id, depth, cells } = array;
  const known = cells.filter((cell) => cell !== null).length;

  function find(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    on.onIndexOf(Number(new FormData(event.currentTarget).get("value")));
  }

  return (
    <li
      className="array"
      onClickCapture={(event) => {
        // Bấm đúp chỉ tính là một lần, nếu không lần hai che mất số lần gọi hàm.
        if (event.detail > 1) {
          event.preventDefault();
          event.stopPropagation();
        }
      }}
    >
      <div className="row" style={{ paddingInlineStart: depth * 16 }}>
        <h3>{title}</h3>
        <small>
          Đã có {known}/{cells.length} giá trị
        </small>
      </div>
      <ol className="cells" aria-label={`Các phần tử của ${name}`}>
        {cells.map((cell, index) => (
          <li key={index}>
            <button
              className={cell === null ? "cell unknown" : "cell"}
              aria-label={`${name}[${index}]: ${cell ?? "chưa tính"}`}
              onClick={() => on.onAt(index)}
            >
              <small>{index}</small>
              {cell ?? "?"}
            </button>
          </li>
        ))}
      </ol>
      <div className="commands">
        <form onSubmit={find}>
          <label htmlFor={`find-${id}`}>Tìm trong {name}</label>
          <input
            id={`find-${id}`}
            name="value"
            type="number"
            min={-999_999_999}
            max={999_999_999}
            required
          />
          <button aria-label={`Tìm ${name}`}>Tìm</button>
        </form>
        <button onClick={on.onValues} aria-label={`Tính hết ${name}`}>
          Tính hết
        </button>
        <MapForm id={id} name={name} onMap={on.onMap} />
      </div>
    </li>
  );
}

function MapForm({
  id,
  name,
  onMap,
}: Pick<Props, "name" | "onMap"> & { id: number }) {
  const [op, setOp] = useState<Op>("add");
  const [sending, setSending] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (sending) return; // Bấm đúp không được tạo hai array.
    const k = Number(new FormData(event.currentTarget).get("k"));
    setSending(true);
    await onMap(op, k);
    setSending(false);
  }

  return (
    <form onSubmit={submit}>
      <label htmlFor={`op-${id}`}>Map từ {name}</label>
      <select
        id={`op-${id}`}
        value={op}
        onChange={(event) => setOp(event.target.value as Op)}
      >
        {Object.entries(OPS).map(([value, { label }]) => (
          <option key={value} value={value}>
            {label}
          </option>
        ))}
      </select>
      <label className="k">
        k
        <input
          name="k"
          type="number"
          min={OPS[op].min}
          max={OPS[op].max}
          defaultValue={2}
          required
        />
      </label>
      <button aria-label={`Map ${name}`} aria-disabled={sending}>
        Map
      </button>
    </form>
  );
}
