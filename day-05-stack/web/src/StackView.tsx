import type { ReactNode } from "react";
import type { Snapshot } from "./types";

interface Row {
  value: ReactNode;
  tag?: string;
}

export function StackView({ stack }: { stack: Snapshot }) {
  return (
    <div className="columns">
      <Column
        title="Stack chính"
        note={`${stack.items.length}/${stack.capacity} phần tử`}
        rows={stack.items.map((value, i) => ({
          value,
          tag: i === 0 ? "Top" : undefined,
        }))}
      />
      <Column
        title="Stack phụ"
        note="min × số lần"
        rows={stack.mins.map(({ value, count }, i) => ({
          value: (
            <>
              {value} <small>× {count}</small>
            </>
          ),
          tag: i === 0 ? "Min" : undefined,
        }))}
      />
    </div>
  );
}

function Column(props: { title: string; note: string; rows: Row[] }) {
  const { title, note, rows } = props;
  return (
    <section className="column">
      <h3>
        {title} <small>{note}</small>
      </h3>
      {rows.length === 0 ? (
        <p className="empty">Đang rỗng.</p>
      ) : (
        <ol className="cells" aria-label={`${title}, từ đỉnh xuống đáy`}>
          {rows.map(({ value, tag }, i) => (
            // Vị trí tính từ đáy không đổi khi push hay pop.
            <li key={rows.length - i} className={tag && "top"}>
              <span>{value}</span>
              {tag && <strong>{tag}</strong>}
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
