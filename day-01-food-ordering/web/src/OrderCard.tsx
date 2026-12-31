import type { ReactNode } from "react";
import { transition } from "./api";
import {
  ACTION_LABEL,
  STATUS_LABEL,
  money,
  type Order,
  type Role,
  type Run,
} from "./types";

interface Props {
  order: Order;
  role: Role;
  disabled: boolean;
  run: Run;
  children?: ReactNode;
}

/** Thẻ đơn hàng. Nút bấm lấy từ order.actions do server tính. */
export function OrderCard({ order, role, disabled, run, children }: Props) {
  const actions = order.actions.filter((action) => action.role === role);
  return (
    <li className="order">
      <div className="row">
        <h3>{order.id}</h3>
        <span className="status" data-status={order.status}>
          {STATUS_LABEL[order.status]}
        </span>
      </div>
      <ul className="lines">
        {order.lines.map((line) => (
          <li key={line.itemId}>
            {line.quantity} × {line.name}
          </li>
        ))}
      </ul>
      <p className="row">
        <span>Tổng</span>
        <strong>{money(order.total)}</strong>
      </p>
      {children}
      {actions.length > 0 && (
        <div className="actions">
          {actions.map(({ to }, index) => (
            <button
              // Key theo vị trí để nút của bước sau giữ focus của bước trước.
              key={index}
              className={to === "CANCELLED" ? "quiet" : "primary"}
              disabled={disabled}
              aria-label={`${ACTION_LABEL[to]} ${order.id}`}
              onClick={(event) => {
                // Bỏ qua lần bấm thứ hai của double-click, vì nút lúc đó
                // có thể đã là bước tiếp theo.
                if (event.detail > 1) return;
                run(() => transition(order.id, to, role));
              }}
            >
              {ACTION_LABEL[to]}
            </button>
          ))}
        </div>
      )}
    </li>
  );
}
