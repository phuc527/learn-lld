import { useCallback, useEffect, useRef, useState } from "react";
import { getPeople } from "./api";
import type { Person } from "./types";

export function usePeople(viewer: string) {
  // Lưu kèm người xem, vì cột "following" khác nhau tùy người.
  const [saved, setSaved] = useState<{ of: string; list: Person[] }>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const current = useRef(viewer);
  // Chỉ kết quả mới nhất được ghi; lần tải cũ về muộn thì bỏ.
  const turn = useRef(0);

  const save = useCallback((of: string, list: Person[]) => {
    if (of !== current.current) return;
    turn.current++;
    setSaved({ of, list });
    setError("");
    setBusy(false);
  }, []);

  const load = useCallback(async () => {
    if (viewer !== current.current) return false; // Lệnh của người đã rời đi.
    const mine = ++turn.current;
    setBusy(true);
    try {
      const list = await getPeople(viewer);
      if (mine !== turn.current) return false;
      save(viewer, list);
      return true;
    } catch (cause) {
      if (mine === turn.current) {
        setError((cause as Error).message);
        setBusy(false);
      }
      return false;
    }
  }, [viewer, save]);

  useEffect(() => {
    current.current = viewer;
    setError("");
    void load();
  }, [viewer, load]);

  return {
    people: saved?.of === viewer ? saved.list : null,
    // Tên thì như nhau với mọi người xem, nên ô chọn không bị trống khi đổi.
    everyone: saved?.list ?? [],
    error,
    busy,
    load,
    save,
  };
}
