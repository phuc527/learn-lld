import { useRef, useState } from "react";
import { retryJob } from "./api";
import { KINDS, STATUS_LABEL, type Job } from "./types";

interface Props {
  job: Job;
  offline: boolean;
  onRetried: () => void;
}

const seconds = (ms: number) =>
  `${(ms / 1000).toLocaleString("vi-VN", { maximumFractionDigits: 1 })} giây`;

export function JobCard({ job, offline, onRetried }: Props) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const button = useRef<HTMLButtonElement>(null);
  const heading = useRef<HTMLHeadingElement>(null);

  const retry = async () => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await retryJob(job.id);
      // Nút sắp biến mất. Nếu focus còn ở đó thì đưa về tiêu đề của job này.
      if (document.activeElement === button.current) heading.current?.focus();
      onRetried();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Có lỗi xảy ra.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <li className="job">
      <div className="row">
        <h3 ref={heading} tabIndex={-1}>
          {job.id} <small>{KINDS[job.kind].label}</small>
        </h3>
        <span className="status" data-status={job.status}>
          {STATUS_LABEL[job.status]}
          {job.status === "WAITING_RETRY" &&
            ` sau ${Math.ceil(job.retryInMs / 1000)} giây`}
        </span>
      </div>
      {job.attempts.length > 0 && (
        <ol className="attempts">
          {job.attempts.map((attempt, index) => (
            <li key={index}>
              Lần {index + 1}, {seconds(attempt.durationMs)}:{" "}
              {attempt.error || "thành công"}
            </li>
          ))}
        </ol>
      )}
      {job.status === "FAILED" && (
        <div className="actions">
          <button
            ref={button}
            disabled={offline}
            aria-disabled={busy}
            aria-label={`Chạy lại ${job.id}`}
            onClick={(event) => event.detail < 2 && retry()}
          >
            Chạy lại
          </button>
        </div>
      )}
      {job.status === "FAILED" && error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </li>
  );
}
