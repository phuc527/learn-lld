import type { FormEvent } from "react";
import type { Draft } from "./App";

const MAX = 280;

interface Props {
  draft: Draft;
  onText: (text: string) => void;
  onSubmit: () => void;
}

export function Composer({ draft, onText, onSubmit }: Props) {
  const { text, sending } = draft;
  // Đếm theo ký tự Unicode như server, để emoji chỉ tính là một.
  const length = [...text.trim()].length;
  const tooLong = length > MAX;
  const blocked = sending || tooLong || length === 0;

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!blocked) onSubmit();
  }

  return (
    <form className="panel" onSubmit={submit}>
      <label htmlFor="tweet">Bạn đang nghĩ gì?</label>
      <textarea
        id="tweet"
        rows={3}
        value={text}
        readOnly={sending}
        aria-describedby="tweet-count"
        aria-invalid={tooLong}
        onChange={(event) => onText(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === "Enter" && (event.ctrlKey || event.metaKey))
            event.currentTarget.form?.requestSubmit();
        }}
      />
      <div className="row">
        <small id="tweet-count" className={tooLong ? "error" : undefined}>
          {length}/{MAX} ký tự
        </small>
        {/* Tách khỏi số đếm, để chỉ đọc lên lúc vượt giới hạn, không phải mỗi phím. */}
        <small role="status" className="error">
          {tooLong && "Quá dài, chưa đăng được."}
        </small>
        <button className="primary" aria-disabled={blocked}>
          {sending ? "Đang đăng…" : "Đăng"}
        </button>
      </div>
    </form>
  );
}
