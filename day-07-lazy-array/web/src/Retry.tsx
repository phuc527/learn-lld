interface Props {
  error: string;
  busy: boolean;
  onRetry: () => void;
}

export function Retry({ error, busy, onRetry }: Props) {
  return (
    <p role="alert" className="error">
      {/* Chữ đổi khi thử lại, nên cùng một lỗi lặp lại vẫn được đọc lên. */}
      {busy ? "Đang tải lại…" : error}{" "}
      <button onClick={() => !busy && onRetry()} aria-disabled={busy}>
        Tải lại
      </button>
    </p>
  );
}
