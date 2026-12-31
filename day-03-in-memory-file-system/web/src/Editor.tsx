import {
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type RefObject,
} from "react";
import { save } from "./api";
import { useAction } from "./useAction";

interface Props {
  path: string;
  initial: string;
  /** App đọc cờ này để hỏi trước khi bỏ nội dung chưa lưu. */
  dirtyRef: RefObject<boolean>;
  onSaving: () => void;
  onSaved: () => void;
  onClose: () => void;
}

export function Editor(props: Props) {
  const { path, initial, dirtyRef, onSaving, onSaved, onClose } = props;
  const [saved, setSaved] = useState(initial);
  const [draft, setDraft] = useState(initial);
  const [message, setMessage] = useState("");
  const { busy, error, run } = useAction();
  const heading = useRef<HTMLHeadingElement>(null);
  const changed = draft !== saved;
  // Đang lưu cũng tính là chưa lưu: chưa biết server sẽ giữ bản nào.
  const dirty = changed || busy;

  useEffect(() => heading.current?.focus(), []);

  useEffect(() => {
    dirtyRef.current = dirty;
    if (!dirty) return;
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => {
      dirtyRef.current = false;
      window.removeEventListener("beforeunload", warn);
    };
  }, [dirty, dirtyRef]);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!changed) return;
    run(async () => {
      onSaving();
      await save(path, draft);
      // Người dùng có thể gõ tiếp trong lúc lưu, nên chỉ ghi nhận bản đã gửi.
      setSaved(draft);
      setMessage("Đã lưu.");
      onSaved();
    });
  };

  return (
    <form className="editor" onSubmit={submit}>
      <h2 ref={heading} tabIndex={-1}>
        {path}
      </h2>
      <label className="field">
        Nội dung
        <textarea
          value={draft}
          rows={14}
          spellCheck={false}
          onChange={(event) => {
            setDraft(event.target.value);
            setMessage("");
          }}
        />
      </label>
      <div className="actions">
        <button className="primary" aria-disabled={busy || !changed}>
          Lưu
        </button>
        <button type="button" onClick={onClose}>
          Đóng
        </button>
      </div>
      <p role="status">
        {busy ? "Đang lưu…" : changed ? "Có thay đổi chưa lưu." : message}
      </p>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </form>
  );
}
