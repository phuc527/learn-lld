import { useEffect, useRef, useState, type FormEvent } from "react";
import { removeTweet } from "./api";
import type { Tweet } from "./types";

interface Props {
  viewer: string;
  tweet: Tweet;
  onClose: () => void;
  onDeleted: (tweet: Tweet) => void;
}

/** Khung dùng <dialog> của trình duyệt: có sẵn giữ focus, Esc và lớp nền. */
export function DeleteDialog({ viewer, tweet, onClose, onDeleted }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!dialog.current?.open) dialog.current?.showModal();
    // Enter bị giữ hoặc bấm nhầm không được xóa ngay.
    cancel.current?.focus();
  }, []);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await removeTweet(viewer, tweet.id);
      dialog.current?.close(); // Đóng trước, để con trỏ không bị trả về nút cũ.
      onDeleted(tweet);
    } catch (cause) {
      setError((cause as Error).message);
      setBusy(false);
    }
  }

  return (
    <dialog
      ref={dialog}
      aria-labelledby="delete-title"
      aria-describedby="delete-text"
      onClose={onClose}
      // Đang gửi thì không cho Esc đóng, để không mất thông báo kết quả.
      // Chrome bỏ qua onCancel ở lần Esc thứ hai, nên chặn cả phím.
      onCancel={(event) => busy && event.preventDefault()}
      onKeyDown={(event) =>
        busy && event.key === "Escape" && event.preventDefault()
      }
    >
      <form onSubmit={submit}>
        <h2 id="delete-title">Xóa tweet này?</h2>
        <p id="delete-text" className="text">
          {tweet.text}
        </p>
        <p>
          Tweet sẽ biến mất khỏi feed của mọi người và không khôi phục được.
        </p>
        {error && (
          <p role="alert" className="error">
            {error}
          </p>
        )}
        <div className="actions">
          <button className="danger" aria-disabled={busy}>
            {busy ? "Đang xóa…" : "Xóa"}
          </button>
          <button
            ref={cancel}
            type="button"
            aria-disabled={busy}
            onClick={() => !busy && dialog.current?.close()}
          >
            Hủy
          </button>
        </div>
      </form>
    </dialog>
  );
}
