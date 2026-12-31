import { type FormEvent, useState } from "react";
import { runRace } from "./api";
import type { RaceResult } from "./types";

export function RacePanel() {
  const [items, setItems] = useState("3");
  const [workers, setWorkers] = useState("8");
  const [result, setResult] = useState<RaceResult | null>(null);
  const [run, setRun] = useState(0);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    try {
      setResult(await runRace(Number(items), Number(workers)));
      setError("");
    } catch (cause) {
      setResult(null);
      setError((cause as Error).message);
    } finally {
      setRun((n) => n + 1);
      setBusy(false);
    }
  }

  return (
    <section className="panel" aria-labelledby="race-title">
      <h2 id="race-title">Thí nghiệm: nhiều worker cùng Pop</h2>
      <p>
        Mỗi method đều đã khóa. Nhưng nếu worker hỏi "còn phần tử không?" rồi
        mới Pop, worker khác có thể lấy mất ở giữa hai bước. Ở đây các worker
        được cho đợi nhau giữa hai bước, nên lỗi luôn xảy ra; ngoài thực tế nó
        chỉ xuất hiện thỉnh thoảng.
      </p>
      <form className="race" onSubmit={submit}>
        <Count label="Số phần tử" value={items} onChange={setItems} />
        <Count label="Số worker" value={workers} onChange={setWorkers} />
        <button className="primary" aria-disabled={busy}>
          Chạy
        </button>
      </form>
      <div role="status" aria-busy={busy}>
        {/* key mới để lần chạy cho kết quả giống hệt vẫn được đọc lên. */}
        <div key={run}>
          {run > 0 && <small>Lần chạy {run}</small>}
          {error && <p className="error">{error}</p>}
          {result && <Outcome result={result} />}
        </div>
      </div>
    </section>
  );
}

function Outcome({ result }: { result: RaceResult }) {
  const { items, workers, checkThenPop, popOnly } = result;
  return (
    <div className="outcome">
      <p>
        {workers} worker, {items} phần tử:
      </p>
      <div className="columns">
        <section className="column">
          <h3>Kiểm tra rồi Pop</h3>
          <ul>
            <li>{checkThenPop.sawItem} worker thấy còn phần tử</li>
            <li>{checkThenPop.got} worker lấy được</li>
            <li className={checkThenPop.missed > 0 ? "error" : undefined}>
              {checkThenPop.missed} worker thấy còn nhưng lấy hụt
            </li>
          </ul>
        </section>
        <section className="column">
          <h3>Chỉ Pop, rồi xem ok</h3>
          <ul>
            <li>{popOnly.got} worker lấy được</li>
            <li>{popOnly.toldEmpty} worker được báo là stack rỗng</li>
            <li>0 worker bị hụt bất ngờ</li>
          </ul>
        </section>
      </div>
      {checkThenPop.missed === 0 && (
        <p>Đủ phần tử cho mọi worker nên không ai hụt. Hãy tăng số worker.</p>
      )}
    </div>
  );
}

function Count(props: {
  label: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <label>
      {props.label}
      <input
        type="number"
        required
        min={1}
        max={100}
        value={props.value}
        onChange={(event) => props.onChange(event.target.value)}
      />
    </label>
  );
}
