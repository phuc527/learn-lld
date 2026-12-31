import { useRef, useState, type FormEvent } from "react";
import { submitJob } from "./api";
import { KINDS, type Kind } from "./types";

interface Request {
  key: string;
  kind: Kind;
}

interface Props {
  offline: boolean;
  onSubmitted: () => void;
}

export function SubmitForm({ offline, onSubmitted }: Props) {
  const [kind, setKind] = useState<Kind>("flaky");
  const [sent, setSent] = useState<Request | null>(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // Key của các request chưa rõ kết quả. Gửi lại cùng loại job sẽ dùng lại key.
  const pending = useRef<Partial<Record<Kind, string>>>({});

  const send = async (request: Request) => {
    if (busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const { job, replayed } = await submitJob(request.key, request.kind);
      setSent(request);
      setMessage(
        replayed
          ? `Server trả lại ${job.id}, không tạo job mới.`
          : `Đã nhận ${job.id}.`,
      );
      if (pending.current[request.kind] === request.key) {
        delete pending.current[request.kind];
      }
      onSubmitted();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Có lỗi xảy ra.");
    } finally {
      setBusy(false);
    }
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    const key = (pending.current[kind] ??= crypto.randomUUID());
    send({ key, kind });
  };

  return (
    <form className="panel" onSubmit={submit}>
      <h2>Gửi job</h2>
      <fieldset disabled={offline}>
        <legend>Kết quả giả lập</legend>
        {(Object.keys(KINDS) as Kind[]).map((value) => (
          <label key={value} className="choice">
            <input
              type="radio"
              name="kind"
              value={value}
              checked={kind === value}
              onChange={() => setKind(value)}
            />
            <span>
              {KINDS[value].label}
              <small>{KINDS[value].hint}</small>
            </span>
          </label>
        ))}
      </fieldset>
      <div className="actions">
        <button
          className="primary"
          disabled={offline}
          aria-disabled={busy}
          onClick={(event) => {
            // Lần bấm thứ hai của double-click không được tạo thêm job.
            if (event.detail > 1) event.preventDefault();
          }}
        >
          Gửi job
        </button>
        {sent && (
          <button
            type="button"
            disabled={offline}
            aria-disabled={busy}
            onClick={() => send(sent)}
          >
            Gửi lại request vừa rồi
          </button>
        )}
      </div>
      <p role="status">{message}</p>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </form>
  );
}
