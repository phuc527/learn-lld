import { useEffect, useRef, useState } from "react";
import { list, read } from "./api";
import { isWithin, type Listing } from "./types";

export interface OpenFile {
  // Đổi tên file đang mở không được làm mất bản nháp, nên key không dùng path.
  id: number;
  path: string;
  content: string;
}

/**
 * Giữ thư mục đang xem và file đang mở.
 *
 * Mạng chậm có thể trả kết quả sai thứ tự, nên mỗi nhóm request có một số đếm:
 * chỉ request mới nhất được áp dụng, các kết quả cũ bị bỏ.
 */
export function useExplorer(mayDiscard: () => boolean) {
  const [listing, setListing] = useState<Listing | null>(null);
  const [open, setOpen] = useState<OpenFile | null>(null);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(0);
  const listSeq = useRef(0);
  const readSeq = useRef(0);
  // target là nơi người dùng muốn đến, shown là nơi đang hiện trên màn hình.
  const target = useRef("/");
  const shown = useRef("/");
  const reading = useRef("");

  const latest = async <T>(
    seq: { current: number },
    load: () => Promise<T>,
    apply: (value: T) => void,
    onFail?: () => void,
  ) => {
    const id = ++seq.current;
    setPending((n) => n + 1);
    setError("");
    try {
      const value = await load();
      if (id === seq.current) apply(value);
    } catch (cause) {
      if (id !== seq.current) return;
      onFail?.();
      setError(cause instanceof Error ? cause.message : "Có lỗi xảy ra.");
    } finally {
      setPending((n) => n - 1);
    }
  };

  const goTo = (path: string) => {
    target.current = path;
    return latest(
      listSeq,
      () => list(path),
      (next) => {
        shown.current = next.path;
        setListing(next);
      },
      () => (target.current = shown.current),
    );
  };

  const openFile = (path: string) => {
    reading.current = path;
    return latest(
      readSeq,
      () => read(path),
      (file) => {
        // Hỏi sau khi tải xong, vì người dùng có thể gõ trong lúc chờ.
        if (!mayDiscard()) return;
        setOpen({
          id: readSeq.current,
          path: file.path,
          content: file.content,
        });
      },
    );
  };

  /** Bỏ file đang tải dở nếu nó nằm trong path, vì kết quả sẽ là bản cũ. */
  const dropRead = (path: string) => {
    if (isWithin(reading.current, path)) readSeq.current++;
  };

  /** Cập nhật mọi đường dẫn đang giữ sau khi from bị chuyển hoặc xóa (to = null). */
  const relocate = (from: string, to: string | null) => {
    dropRead(from);
    const parent = from.slice(0, from.lastIndexOf("/")) || "/";
    for (const dir of [target, shown]) {
      if (!isWithin(dir.current, from)) continue;
      dir.current = to === null ? parent : to + dir.current.slice(from.length);
    }
    setOpen((file) => {
      if (!file || !isWithin(file.path, from)) return file;
      if (to === null) return null;
      return { ...file, path: to + file.path.slice(from.length) };
    });
  };

  useEffect(() => {
    goTo("/");
    // Chỉ tải một lần khi mở trang.
  }, []);

  return {
    listing,
    open,
    error,
    busy: pending > 0,
    goTo,
    refresh: () => goTo(target.current),
    openFile,
    dropRead,
    closeFile: () => setOpen(null),
    relocate,
  };
}
