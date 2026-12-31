import { OrderCard } from "./OrderCard";
import type { FoodState, Run } from "./types";

interface Props {
  state: FoodState;
  disabled: boolean;
  run: Run;
}

const KITCHEN = ["PLACED", "ACCEPTED", "PREPARING", "READY"];

export function RestaurantPanel({ state, disabled, run }: Props) {
  // Đơn cũ nhất lên đầu để bếp làm theo thứ tự.
  const orders = state.orders
    .filter((order) => KITCHEN.includes(order.status))
    .reverse();

  return (
    <section className="panel" aria-labelledby="restaurant-title">
      <h2 id="restaurant-title" tabIndex={-1}>
        Nhà hàng
      </h2>
      {orders.length === 0 ? (
        <p className="empty">Chưa có đơn cần làm. Đơn mới sẽ tự hiện ở đây.</p>
      ) : (
        <ul className="orders">
          {orders.map((order) => {
            const restaurant = state.restaurants.find(
              (r) => r.id === order.restaurantId,
            );
            const rider = state.riders.find((r) => r.id === order.riderId);
            return (
              <OrderCard
                key={order.id}
                order={order}
                role="restaurant"
                disabled={disabled}
                run={run}
              >
                <p className="note">
                  {restaurant?.name}
                  {order.status === "READY" &&
                    (rider
                      ? `. ${rider.name} đang đến lấy.`
                      : ". Đang chờ tài xế rảnh.")}
                </p>
              </OrderCard>
            );
          })}
        </ul>
      )}
    </section>
  );
}
