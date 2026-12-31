import { useState, type FormEvent } from "react";
import { createDir, createFile } from "./api";
import { useAction } from "./useAction";

interface Props {
  cwd: string;
  onCreated: () => void;
}

export function CreateForm({ cwd, onCreated }: Props) {
  const [name, setName] = useState("");
  const [message, setMessage] = useState("");
  const { busy, error, run } = useAction();

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const { submitter } = event.nativeEvent as SubmitEvent;
    const create =
      (submitter as HTMLButtonElement | null)?.value === "dir"
        ? createDir
        : createFile;
    setMessage("");
    run(async () => {
      const entry = await create(`${cwd}/${name}`);
      // Giữ lại nếu người dùng đã gõ tên tiếp theo trong lúc chờ.
      setName((current) => (current === name ? "" : current));
      setMessage(`Đã tạo ${entry.path}.`);
      onCreated();
    });
  };

  return (
    <form className="create" onSubmit={submit}>
      <label className="field">
        Tên mục mới
        <input
          value={name}
          required
          autoComplete="off"
          aria-describedby="create-hint"
          onChange={(event) => setName(event.target.value)}
        />
      </label>
      <small id="create-hint">
        Thư mục nhận cả đường dẫn nhiều tầng, ví dụ du-an/2026/bao-cao.
      </small>
      <div className="actions">
        <button value="file" aria-disabled={busy}>
          Tạo file
        </button>
        <button value="dir" aria-disabled={busy}>
          Tạo thư mục
        </button>
      </div>
      <p role="status">{busy ? "Đang tạo…" : message}</p>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </form>
  );
}
