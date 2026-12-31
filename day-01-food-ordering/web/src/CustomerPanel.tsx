import { useRef, useState } from "react";
import { placeOrder } from "./api";
import { OrderCard } from "./OrderCard";
import { money, type FoodState, type Run } from "./types";

const MAX_QUANTITY = 20;

interface Props {
  state: FoodState;
  disabled: boolean;
  run: Run;
}

export function CustomerPanel({ state, disabled, run }: Props) {
  const [restaurantId, setRestaurantId] = useState(state.restaurants[0].id);
  const [cart, setCart] = useState<Record<string, number>>({});
  // Giữ nguyên key khi bấm lại sau lỗi mạng; đổi key khi giỏ hàng thay đổi.
  const key = useRef(crypto.randomUUID());

  const restaurant = state.restaurants.find((r) => r.id === restaurantId)!;
  const items = restaurant.menu
    .map((m) => ({ itemId: m.id, quantity: cart[m.id] ?? 0 }))
    .filter((item) => item.quantity > 0);
  const total = restaurant.menu.reduce(
    (sum, m) => sum + m.price * (cart[m.id] ?? 0),
    0,
  );

  const updateCart = (next: Record<string, number>) => {
    setCart(next);
    key.current = crypto.randomUUID();
  };

  const submit = async () => {
    if (items.length === 0) return;
    const ok = await run(() => placeOrder(key.current, restaurantId, items));
    if (ok) updateCart({});
  };

  return (
    <section className="panel" aria-labelledby="customer-title">
      <h2 id="customer-title" tabIndex={-1}>
        Khách hàng
      </h2>
      <label className="field">
        Nhà hàng
        <select
          value={restaurantId}
          disabled={disabled}
          onChange={(event) => {
            setRestaurantId(event.target.value);
            updateCart({});
          }}
        >
          {state.restaurants.map((r) => (
            <option key={r.id} value={r.id}>
              {r.name}
            </option>
          ))}
        </select>
      </label>

      <ul className="menu">
        {restaurant.menu.map((m) => {
          const quantity = cart[m.id] ?? 0;
          const change = (delta: number) => {
            const next = quantity + delta;
            if (next < 0 || next > MAX_QUANTITY) return;
            updateCart({ ...cart, [m.id]: next });
          };
          return (
            <li key={m.id} className="row">
              <span>
                {m.name}
                <small>{money(m.price)}</small>
              </span>
              <span className="stepper">
                <button
                  aria-label={`Bớt ${m.name}`}
                  disabled={disabled}
                  aria-disabled={quantity === 0}
                  onClick={() => change(-1)}
                >
                  −
                </button>
                <output aria-label={`Số lượng ${m.name}`}>{quantity}</output>
                <button
                  aria-label={`Thêm ${m.name}`}
                  disabled={disabled}
                  aria-disabled={quantity === MAX_QUANTITY}
                  onClick={() => change(1)}
                >
                  +
                </button>
              </span>
            </li>
          );
        })}
      </ul>

      <button
        className="primary wide"
        disabled={disabled}
        aria-disabled={items.length === 0}
        onClick={submit}
      >
        {items.length === 0 ? "Chọn món để đặt" : `Đặt đơn, ${money(total)}`}
      </button>

      {state.orders.length === 0 ? (
        <p className="empty">Bạn chưa có đơn nào.</p>
      ) : (
        <ul className="orders">
          {state.orders.map((order) => (
            <OrderCard
              key={order.id}
              order={order}
              role="customer"
              disabled={disabled}
              run={run}
            />
          ))}
        </ul>
      )}
    </section>
  );
}
