import { useEffect, useRef, useState } from "react";
import { CustomerPanel } from "./CustomerPanel";
import { RestaurantPanel } from "./RestaurantPanel";
import { RiderPanel } from "./RiderPanel";
import type { Run } from "./types";
import { useFoodState } from "./useFoodState";

export function App() {
  const { state, status } = useFoodState();
  // Chặn bấm chồng lệnh mà không khóa nút, vì khóa nút làm mất focus bàn phím.
  const busy = useRef(false);
  const [error, setError] = useState("");

  const run: Run = async (task) => {
    if (busy.current) return false;
    busy.current = true;
    setError("");
    try {
      await task();
      return true;
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Có lỗi xảy ra.");
      return false;
    } finally {
      busy.current = false;
    }
  };

  // Khi nút đang focus biến mất cùng đơn hàng, đưa focus về tiêu đề cột đó.
  const focusedPanel = useRef<Element | null>(null);
  useEffect(() => {
    if (focusedPanel.current && document.activeElement === document.body) {
      focusedPanel.current.querySelector("h2")?.focus();
    }
  }, [state]);

  const offline = status === "offline";
  const panel = { disabled: offline, run };

  return (
    <main>
      <header>
        <h1>Đặt và giao đồ ăn</h1>
        <p>Đặt món ở cột khách, rồi xử lý đơn lần lượt ở hai cột còn lại.</p>
      </header>

      <div role="alert">
        {offline && (
          <p className="banner">
            Mất kết nối với máy chủ. Trang đang tự kết nối lại.
          </p>
        )}
        {error && <p className="banner">{error}</p>}
      </div>

      {state ? (
        <div
          className="panels"
          onFocus={(e) => (focusedPanel.current = e.target.closest("section"))}
          onBlur={() => (focusedPanel.current = null)}
        >
          <CustomerPanel state={state} {...panel} />
          <RestaurantPanel state={state} {...panel} />
          <RiderPanel state={state} {...panel} />
        </div>
      ) : (
        !offline && <p role="status">Đang tải dữ liệu…</p>
      )}
    </main>
  );
}
