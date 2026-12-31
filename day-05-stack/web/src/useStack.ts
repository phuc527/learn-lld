import { useCallback, useEffect, useRef, useState } from "react";
import * as api from "./api";
import type { Kind, Snapshot, Value } from "./types";

interface Notice {
  id: number;
  kind: Kind;
  text: string;
  isError: boolean;
}

// Giữ riêng trạng thái của từng stack, nên đổi kiểu giữa chừng thì kết quả về
// muộn vẫn vào đúng chỗ.
type Stacks = Partial<Record<Kind, Snapshot>>;

const NAMES: Record<Kind, string> = { numbers: "số", words: "chữ" };

export function useStack(kind: Kind) {
  const [stacks, setStacks] = useState<Stacks>({});
  const [notice, setNotice] = useState<Notice | null>(null);
  const [pending, setPending] = useState(0);
  // Bản mới nhất, để so min trước và sau một lệnh mà không chờ render.
  const latest = useRef<Stacks>({});

  const save = useCallback(
    (stack: Snapshot) => {
      latest.current = { ...latest.current, [kind]: stack };
      setStacks(latest.current);
    },
    [kind],
  );

  const tell = useCallback(
    (text: string, isError = false) =>
      setNotice((old) => ({ id: (old?.id ?? 0) + 1, kind, text, isError })),
    [kind],
  );

  const load = useCallback(async () => {
    setPending((n) => n + 1);
    try {
      save(await api.getStack(kind));
      // Giữ lại lỗi của stack kia: nó về sau khi người dùng đã đổi kiểu.
      setNotice((old) => (old?.isError && old.kind === kind ? null : old));
      return true;
    } catch (error) {
      tell((error as Error).message, true);
      return false;
    } finally {
      setPending((n) => n - 1);
    }
  }, [kind, save, tell]);

  useEffect(() => {
    setNotice(null);
    void load();
    // Tab khác có thể đã đổi stack trong lúc tab này bị ẩn.
    const onVisible = () => {
      if (document.visibilityState === "visible") void load();
    };
    document.addEventListener("visibilitychange", onVisible);
    return () => document.removeEventListener("visibilitychange", onVisible);
  }, [load]);

  /** Chạy một lệnh, báo kết quả, và trả về lệnh có thành công không. */
  async function run(
    name: string,
    command: () => Promise<{ stack: Snapshot; done: string }>,
  ): Promise<boolean> {
    setPending((n) => n + 1);
    try {
      const { stack, done } = await command();
      const before = latest.current[kind];
      save(stack);
      tell(`${done} ${before ? describeMin(before.min, stack.min) : ""}`);
      return true;
    } catch (error) {
      tell(`Chưa ${name} được. ${(error as Error).message}`, true);
      // Lệnh bị từ chối thường vì tab khác vừa đổi stack: lấy lại bản mới.
      // Không chờ, để form biết ngay là lệnh đã lỗi.
      void api.getStack(kind).then(save, () => {});
      return false;
    } finally {
      setPending((n) => n - 1);
    }
  }

  return {
    stack: stacks[kind],
    // Lỗi của stack kia vẫn phải hiện, nếu không người dùng tưởng lệnh đã xong.
    notice: notice?.kind === kind || notice?.isError ? notice : null,
    busy: pending > 0,
    reload: load,
    push: (value: Value) =>
      run(`push ${value} vào stack ${NAMES[kind]}`, async () => ({
        stack: await api.push(kind, value),
        done: `Đã push ${value}.`,
      })),
    pop: () =>
      run(`pop stack ${NAMES[kind]}`, async () => {
        const { popped, stack } = await api.pop(kind);
        return { stack, done: `Đã pop ${popped}.` };
      }),
    clear: () =>
      run(`xóa stack ${NAMES[kind]}`, async () => ({
        stack: await api.clear(kind),
        done: "Đã xóa hết.",
      })),
  };
}

function describeMin(before: Value | null, after: Value | null): string {
  if (before === after) return after === null ? "" : `Min vẫn là ${after}.`;
  if (after === null) return "Stack rỗng nên không còn min.";
  if (before === null) return `Min là ${after}.`;
  return `Min đổi từ ${before} thành ${after}.`;
}
