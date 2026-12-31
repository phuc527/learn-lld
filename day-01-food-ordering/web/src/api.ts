import type { OrderItem, Role, Status, Strategy } from "./types";

async function send(
  method: string,
  path: string,
  body: unknown,
  headers: Record<string, string> = {},
) {
  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers: { "Content-Type": "application/json", ...headers },
      body: JSON.stringify(body),
    });
  } catch {
    throw new Error("Không kết nối được máy chủ. Hãy thử lại.");
  }
  if (!res.ok) {
    const data = await res.json().catch(() => null);
    throw new Error(data?.error ?? `Máy chủ báo lỗi ${res.status}.`);
  }
}

// Các hàm không trả dữ liệu: trạng thái mới luôn về qua SSE (useFoodState).

export const placeOrder = (
  key: string,
  restaurantId: string,
  items: OrderItem[],
) =>
  send("POST", "/orders", { restaurantId, items }, { "Idempotency-Key": key });

export const transition = (orderId: string, to: Status, role: Role) =>
  send("POST", `/orders/${orderId}/transition`, { to, role });

export const setStrategy = (strategy: Strategy) =>
  send("PUT", "/strategy", { strategy });
