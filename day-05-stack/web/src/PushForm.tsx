import { type FormEvent, useRef, useState } from "react";
import type { Kind, Value } from "./types";

interface Props {
  kind: Kind;
  onPush: (value: Value) => Promise<boolean>;
}

export function PushForm({ kind, onPush }: Props) {
  const [text, setText] = useState("");
  const [sending, setSending] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  const isNumber = kind === "numbers";

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (sending) return;
    input.current?.focus();
    setSending(true);
    // Chỉ xóa ô khi đã push xong, để lỗi mạng không làm mất giá trị đã gõ.
    if (await onPush(isNumber ? Number(text) : text)) setText("");
    setSending(false);
  }

  return (
    <form className="push" onSubmit={submit}>
      <label htmlFor="value">
        {isNumber ? "Số cần push" : "Chữ cần push (tối đa 20 ký tự)"}
      </label>
      <input
        id="value"
        ref={input}
        required
        readOnly={sending}
        autoComplete="off"
        value={text}
        onChange={(event) => setText(event.target.value)}
        {...(isNumber
          ? { type: "number", step: 1, min: -1e9, max: 1e9 }
          : { type: "text", maxLength: 20 })}
      />
      <button className="primary" aria-disabled={sending}>
        Push
      </button>
    </form>
  );
}
