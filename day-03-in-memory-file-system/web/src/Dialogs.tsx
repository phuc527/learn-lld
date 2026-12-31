import {
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { move, remove } from "./api";
import { formatSize, type Entry } from "./types";
import { useAction } from "./useAction";

interface FrameProps {
  title: string;
  submitLabel: string;
  danger?: boolean;
  describedBy?: string;
  onClose: () => void;
  /** Hộp thoại tự đóng khi task thành công, và hiện lỗi khi thất bại. */
  task: () => Promise<void>;
  children: ReactNode;
}

/** Khung dùng <dialog> của trình duyệt: có sẵn giữ focus, Esc và lớp nền. */
function DialogForm(props: FrameProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const { busy, error, run } = useAction();

  useEffect(() => {
    if (!dialog.current?.open) dialog.current?.showModal();
    // Enter bị giữ hoặc bấm nhầm không được xóa ngay.
    if (props.danger) cancel.current?.focus();
  }, [props.danger]);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    run(async () => {
      await props.task();
      dialog.current?.close();
    });
  };

  return (
    <dialog
      ref={dialog}
      aria-labelledby="dialog-title"
      aria-describedby={props.describedBy}
      onClose={props.onClose}
      // Đang gửi thì không cho Esc đóng, để không mất thông báo kết quả.
      // Chrome bỏ qua onCancel ở lần Esc thứ hai, nên chặn cả phím.
      onCancel={(event) => busy && event.preventDefault()}
      onKeyDown={(event) =>
        busy && event.key === "Escape" && event.preventDefault()
      }
    >
      <form onSubmit={submit}>
        <h2 id="dialog-title">{props.title}</h2>
        {props.children}
        {error && (
          <p role="alert" className="error">
            {error}
          </p>
        )}
        <div className="actions">
          <button
            className={props.danger ? "danger" : "primary"}
            aria-disabled={busy}
          >
            {busy ? "Đang xử lý…" : props.submitLabel}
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

interface MoveProps {
  entry: Entry;
  onClose: () => void;
  onMoved: (from: string, to: string) => void;
}

export function MoveDialog({ entry, onClose, onMoved }: MoveProps) {
  const [to, setTo] = useState(entry.path);
  return (
    <DialogForm
      title={`Di chuyển ${entry.name}`}
      submitLabel="Di chuyển"
      onClose={onClose}
      task={async () => {
        const moved = await move(entry.path, to);
        onMoved(entry.path, moved.path);
      }}
    >
      <label className="field">
        Đường dẫn mới
        <input
          value={to}
          required
          autoComplete="off"
          aria-describedby="move-hint"
          onChange={(event) => setTo(event.target.value)}
        />
      </label>
      <small id="move-hint">
        Sửa phần cuối để đổi tên, sửa phần trước để chuyển sang thư mục khác.
      </small>
    </DialogForm>
  );
}

interface DeleteProps {
  entry: Entry;
  onClose: () => void;
  unsaved: boolean;
  onDeleted: (path: string) => void;
}

export function DeleteDialog({
  entry,
  unsaved,
  onClose,
  onDeleted,
}: DeleteProps) {
  // Chỉ xóa đệ quy khi người dùng đã được báo là thư mục có nội dung.
  const recursive = entry.items > 0;
  return (
    <DialogForm
      title={`Xóa ${entry.name}?`}
      submitLabel="Xóa"
      danger
      describedBy="delete-text delete-unsaved"
      onClose={onClose}
      task={async () => {
        await remove(entry.path, recursive);
        onDeleted(entry.path);
      }}
    >
      <p id="delete-text">
        {recursive
          ? `Thư mục này có ${entry.items} mục, tổng ${formatSize(entry.size)}. Tất cả sẽ bị xóa và không khôi phục được.`
          : "Mục này sẽ bị xóa và không khôi phục được."}
      </p>
      {unsaved && (
        <p id="delete-unsaved">
          File đang mở có thay đổi chưa lưu, cũng sẽ mất.
        </p>
      )}
    </DialogForm>
  );
}
