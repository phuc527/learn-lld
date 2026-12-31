import { useEffect, useRef, useState } from "react";
import { Breadcrumb } from "./Breadcrumb";
import { CreateForm } from "./CreateForm";
import { DeleteDialog, MoveDialog } from "./Dialogs";
import { Editor } from "./Editor";
import { EntryList } from "./EntryList";
import { formatSize, isWithin, type Entry } from "./types";
import { useExplorer } from "./useExplorer";

interface DialogState {
  type: "move" | "delete";
  entry: Entry;
  /** File đang mở nằm trong entry và có thay đổi chưa lưu. */
  unsaved: boolean;
}

export function App() {
  const dirty = useRef(false);
  const mayDiscard = () =>
    !dirty.current || window.confirm("Bỏ các thay đổi chưa lưu?");
  const explorer = useExplorer(mayDiscard);
  const { listing, open, error, refresh } = explorer;
  const [dialog, setDialog] = useState<DialogState | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const focusHeading = useRef(false);

  // Nút vừa bấm có thể đã biến mất, nên đưa focus về tên thư mục.
  useEffect(() => {
    if (focusHeading.current) heading.current?.focus();
    focusHeading.current = false;
  }, [listing]);

  // Mở thư mục thất bại thì bỏ yêu cầu focus, để lần tải sau không cướp focus.
  useEffect(() => {
    if (error) focusHeading.current = false;
  }, [error]);

  const goTo = (path: string) => {
    focusHeading.current = true;
    explorer.goTo(path);
  };

  // Nút "Tải lại" biến mất ngay khi bấm.
  const reload = () => {
    focusHeading.current = true;
    heading.current?.focus();
    refresh();
  };

  const closeEditor = () => {
    if (!mayDiscard()) return;
    explorer.closeFile();
    heading.current?.focus();
  };

  const showDialog = (type: DialogState["type"], entry: Entry) => {
    const unsaved =
      dirty.current && open !== null && isWithin(open.path, entry.path);
    setDialog({ type, entry, unsaved });
  };

  const onRelocated = (from: string, to: string | null) => {
    focusHeading.current = true;
    explorer.relocate(from, to);
    refresh();
  };

  // Tải lại cả khi hủy: lỗi vừa thấy có thể do danh sách trên màn hình đã cũ.
  const closeDialog = () => {
    setDialog(null);
    refresh();
  };

  return (
    <main>
      <header>
        <h1>Hệ thống file trong bộ nhớ</h1>
        <p>Dữ liệu nằm trong RAM của server, khởi động lại là về ban đầu.</p>
      </header>

      <div role="alert">
        {error && (
          <div className="banner row">
            <p>{error}</p>
            <button onClick={reload}>Tải lại</button>
          </div>
        )}
      </div>

      {listing ? (
        <div className="layout" aria-busy={explorer.busy}>
          <section className="panel" aria-labelledby="folder-title">
            <Breadcrumb path={listing.path} onOpen={goTo} />
            <div className="row">
              <h2 id="folder-title" ref={heading} tabIndex={-1}>
                {listing.name || "Gốc"}
              </h2>
              <small>Tổng {formatSize(listing.size)}</small>
            </div>
            <CreateForm
              key={listing.path}
              cwd={listing.path}
              onCreated={refresh}
            />
            <EntryList
              entries={listing.entries}
              openPath={open?.path}
              onOpen={(entry) =>
                entry.kind === "dir"
                  ? goTo(entry.path)
                  : explorer.openFile(entry.path)
              }
              onMove={(entry) => showDialog("move", entry)}
              onRemove={(entry) => showDialog("delete", entry)}
            />
          </section>
          <section className="panel" aria-label="Nội dung file">
            {open ? (
              <Editor
                key={open.id}
                path={open.path}
                initial={open.content}
                dirtyRef={dirty}
                onSaving={() => explorer.dropRead(open.path)}
                onSaved={refresh}
                onClose={closeEditor}
              />
            ) : (
              <p className="empty">Chọn một file để xem và sửa nội dung.</p>
            )}
          </section>
        </div>
      ) : (
        !error && <p role="status">Đang tải dữ liệu…</p>
      )}

      {dialog?.type === "move" && (
        <MoveDialog
          entry={dialog.entry}
          onClose={closeDialog}
          onMoved={onRelocated}
        />
      )}
      {dialog?.type === "delete" && (
        <DeleteDialog
          entry={dialog.entry}
          onClose={closeDialog}
          unsaved={dialog.unsaved}
          onDeleted={(path) => onRelocated(path, null)}
        />
      )}
    </main>
  );
}
