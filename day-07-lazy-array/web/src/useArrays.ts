import { useCallback, useEffect, useState } from "react";
import * as api from "./api";
import { formula, nameOf } from "./names";
import type { Op, Reply, State } from "./types";

interface Notice {
  id: number; // Đổi mỗi lần, để kết quả giống hệt lần trước vẫn được đọc lên.
  text: string;
  isError: boolean;
  fromLoad: boolean;
}

export function useArrays() {
  const [state, setState] = useState<State | null>(null);
  const [notice, setNotice] = useState<Notice | null>(null);
  const [pending, setPending] = useState(0);

  const tell = useCallback(
    (text: string, isError = false, fromLoad = false) =>
      setNotice((old) => ({
        id: (old?.id ?? 0) + 1,
        text,
        isError,
        fromLoad,
      })),
    [],
  );

  const load = useCallback(async () => {
    setPending((n) => n + 1);
    try {
      setState(await api.getState());
      // Giữ lại lỗi của lệnh: người dùng còn cần đọc nó khi quay lại tab.
      setNotice((old) => (old?.fromLoad ? null : old));
      return true;
    } catch (error) {
      tell((error as Error).message, true, true);
      return false;
    } finally {
      setPending((n) => n - 1);
    }
  }, [tell]);

  useEffect(() => {
    void load();
    // Tab khác có thể đã đọc thêm phần tử trong lúc tab này bị ẩn.
    const onVisible = () => {
      if (document.visibilityState === "visible") void load();
    };
    document.addEventListener("visibilitychange", onVisible);
    return () => document.removeEventListener("visibilitychange", onVisible);
  }, [load]);

  async function run(
    name: string,
    command: () => Promise<Reply>,
    describe: (reply: Reply) => string,
  ) {
    setPending((n) => n + 1);
    try {
      const reply = await command();
      setState(reply.state);
      tell(describe(reply));
    } catch (error) {
      tell(`Chưa ${name} được. ${(error as Error).message}`, true);
      // Lệnh bị từ chối thường vì tab khác vừa làm lại từ đầu: lấy bản mới.
      void api.getState().then(setState, () => {});
    } finally {
      setPending((n) => n - 1);
    }
  }

  return {
    state,
    notice,
    busy: pending > 0,
    reload: load,
    reset: (items: number[]) =>
      run(
        "đổi array nguồn",
        () => api.reset(items),
        () => "Đã đổi array nguồn và bỏ mọi phép map.",
      ),
    map: (parentId: number, op: Op, k: number) =>
      run(
        "map",
        () => api.map(parentId, op, k),
        ({ result, calls, state: { arrays } }) => {
          const created = arrays.find((array) => array.id === result)!;
          const parent = nameOf(arrays, parentId);
          return `Đã tạo ${formula(arrays, created)}, ở cuối nhánh ${parent}. ${called(calls)}`;
        },
      ),
    at: (id: number, index: number) =>
      run(
        "đọc phần tử",
        () => api.at(id, index),
        ({ result, calls, state: { arrays } }) =>
          `${nameOf(arrays, id)}[${index}] = ${result}. ${called(calls)}`,
      ),
    indexOf: (id: number, value: number) =>
      run(
        `tìm ${value}`,
        () => api.indexOf(id, value),
        ({ result, calls, state: { arrays } }) => {
          const name = nameOf(arrays, id);
          return result < 0
            ? `Không có ${value} trong ${name}. ${called(calls)}`
            : `Tìm thấy ${value} ở ${name}[${result}]. ${called(calls)}`;
        },
      ),
    values: (id: number) =>
      run(
        "tính hết",
        () => api.values(id),
        ({ calls, state: { arrays } }) =>
          `Đã có đủ giá trị của ${nameOf(arrays, id)}. ${called(calls)}`,
      ),
  };
}

const called = (calls: number) =>
  calls ? `Gọi hàm ${calls} lần.` : "Không gọi hàm lần nào.";
